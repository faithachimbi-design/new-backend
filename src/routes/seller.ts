import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, requireSeller, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';
import { sendEmail } from '../utils/mailer.js';

export const sellerRouter = Router();

// GET /api/seller/packages - List available seller registration/upgrade packages
sellerRouter.get('/packages', (_req: Request, res: Response) => {
  const packages = Array.from(db.sellerPackages.values()).filter((p) => p.is_active);
  return sendSuccess(res, { packages });
});

// GET /api/seller/status - Check current user's seller status
sellerRouter.get('/status', authenticateToken, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const seller = Array.from(db.sellers.values()).find((s) => s.user_id === userId);
  const pkg = seller?.package_id ? db.sellerPackages.get(seller.package_id) : null;
  const activeProductsCount = Array.from(db.products.values()).filter(
    (p) => p.seller_user_id === userId && p.is_active
  ).length;

  return sendSuccess(res, {
    is_seller: !!seller && seller.verification_status === 'APPROVED',
    seller: seller || null,
    package: pkg || null,
    active_products_count: activeProductsCount,
    max_products_allowed: seller?.products_limit || 0,
  });
});

// POST /api/seller/apply - Existing authenticated user applies and pays to become a seller
sellerRouter.post('/apply', authenticateToken, async (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const user = db.users.get(userId);
  if (!user) return notFound(res, 'User not found');

  const {
    package_id,
    business_name,
    business_category,
    business_description,
    physical_address,
    payment_provider = 'MPESA', // MPESA | CARD | BINANCE
    mpesa_phone_number,
    mpesa_till_number,
    mpesa_paybill_number,
    bank_name,
    bank_account_number,
  } = req.body;

  if (!business_name || !business_category) {
    return badRequest(res, 'Business name and category are required');
  }

  const selectedPkg = db.sellerPackages.get(Number(package_id) || 1);
  if (!selectedPkg) {
    return badRequest(res, 'Invalid seller package selected');
  }

  // Check if seller already exists
  let existingSeller = Array.from(db.sellers.values()).find((s) => s.user_id === userId);
  const now = new Date().toISOString();

  // Create payment record for seller registration
  const paymentId = db.nextPaymentId();
  const txRef = `SELLER-PAY-${Date.now()}-${Math.floor(Math.random() * 1000)}`;

  db.payments.set(paymentId, {
    id: paymentId,
    payment_for: 'SELLER_REGISTRATION',
    reference_id: selectedPkg.id,
    provider: payment_provider.toUpperCase() as any,
    transaction_reference: txRef,
    amount: selectedPkg.price,
    currency: selectedPkg.currency,
    status: 'SUCCESS',
    paid_at: now,
    created_at: now,
  });

  if (!existingSeller) {
    const sellerId = db.nextSellerId();
    existingSeller = {
      id: sellerId,
      user_id: userId,
      business_name,
      business_category,
      business_description: business_description || '',
      physical_address: physical_address || '',
      mpesa_phone_number: mpesa_phone_number || user.phone || '',
      mpesa_till_number: mpesa_till_number || '',
      mpesa_paybill_number: mpesa_paybill_number || '',
      bank_name: bank_name || '',
      bank_account_number: bank_account_number || '',
      package_id: selectedPkg.id,
      products_limit: selectedPkg.products_limit,
      boost_credits: selectedPkg.free_boosts_count,
      verification_status: 'APPROVED',
      rating_average: 5.0,
      rating_count: 0,
      created_at: now,
      updated_at: now,
    };
    db.sellers.set(sellerId, existingSeller);
  } else {
    existingSeller.business_name = business_name;
    existingSeller.business_category = business_category;
    existingSeller.package_id = selectedPkg.id;
    existingSeller.products_limit = selectedPkg.products_limit;
    existingSeller.boost_credits += selectedPkg.free_boosts_count;
    existingSeller.verification_status = 'APPROVED';
    existingSeller.updated_at = now;
  }

  // Update user account type to SELLER
  user.account_type = 'SELLER';
  user.updated_at = now;

  // Send email notification via GoMailer
  await sendEmail({
    to: user.email,
    subject: '🏪 Welcome to Connecta Merchant Studio! Your Seller Account is Active',
    category: 'SELLER',
    html: `
      <div style="font-family: sans-serif; background: #0f172a; color: white; padding: 24px; border-radius: 12px;">
        <h2 style="color: #38bdf8;">Welcome, ${business_name}!</h2>
        <p>Your merchant subscription (<strong>${selectedPkg.name}</strong>) was successfully activated.</p>
        <p>Package allowance: <strong>${selectedPkg.products_limit} products</strong> + <strong>${selectedPkg.free_boosts_count} Free Boosts</strong>.</p>
        <p style="color: #94a3b8; font-size: 13px;">Transaction Ref: ${txRef} | Amount Paid: ${selectedPkg.currency} ${selectedPkg.price.toLocaleString()}</p>
      </div>
    `,
  });

  return sendSuccess(res, {
    message: 'Seller account registered and activated successfully!',
    seller: existingSeller,
    package: selectedPkg,
    payment_reference: txRef,
  }, 201);
});

// POST /api/seller/boost-product - Boost a product to the top of the feed and marketplace
sellerRouter.post('/boost-product', authenticateToken, requireSeller, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const { product_id, duration_days = 7, payment_provider = 'MPESA' } = req.body;

  if (!product_id) return badRequest(res, 'Product ID is required');

  const product = db.products.get(Number(product_id));
  if (!product) return notFound(res, 'Product not found');
  if (product.seller_user_id !== userId) {
    return sendError(res, 'Forbidden: You can only boost your own products', 403);
  }

  const seller = Array.from(db.sellers.values()).find((s) => s.user_id === userId);
  const now = new Date();
  const expiresAt = new Date(now.getTime() + duration_days * 24 * 60 * 60 * 1000).toISOString();

  let usedCredit = false;
  const boostCostKes = duration_days * 150; // KES 150 per day

  if (seller && seller.boost_credits > 0) {
    seller.boost_credits -= 1;
    usedCredit = true;
  } else {
    // Record payment for product boost
    const pId = db.nextPaymentId();
    db.payments.set(pId, {
      id: pId,
      payment_for: 'PRODUCT_BOOST',
      reference_id: product.id,
      provider: payment_provider.toUpperCase() as any,
      transaction_reference: `BOOST-${product.id}-${Date.now()}`,
      amount: boostCostKes,
      currency: 'KES',
      status: 'SUCCESS',
      paid_at: now.toISOString(),
      created_at: now.toISOString(),
    });
  }

  product.is_featured = true;
  product.boost_expires_at = expiresAt;
  product.updated_at = now.toISOString();

  return sendSuccess(res, {
    message: `Product "${product.title}" has been boosted for ${duration_days} days!`,
    boost_expires_at: expiresAt,
    used_free_credit: usedCredit,
    remaining_credits: seller?.boost_credits || 0,
    product,
  });
});

// GET /api/seller/my-products - List current seller's products with analytics
sellerRouter.get('/my-products', authenticateToken, requireSeller, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const seller = Array.from(db.sellers.values()).find((s) => s.user_id === userId);
  const products = Array.from(db.products.values())
    .filter((p) => p.seller_user_id === userId)
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());

  const totalViews = products.reduce((sum, p) => sum + (p.views_count || 0), 0);
  const totalOrders = products.reduce((sum, p) => sum + (p.orders_count || 0), 0);
  const totalValue = products.reduce((sum, p) => sum + p.price * p.stock_quantity, 0);

  return sendSuccess(res, {
    products,
    stats: {
      total_products: products.length,
      limit: seller?.products_limit || 10,
      total_views: totalViews,
      total_orders: totalOrders,
      inventory_value_kes: totalValue,
      boost_credits: seller?.boost_credits || 0,
    },
  });
});
