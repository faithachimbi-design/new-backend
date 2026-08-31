import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, requireSeller, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendSuccessWithMessage, badRequest, notFound, sendError } from '../utils/response.js';
import { Product, Order } from '../types.js';

export const marketplaceRouter = Router();

// GET /api/marketplace/products - List products (boosted/featured products appear first)
marketplaceRouter.get('/products', (req: Request, res: Response) => {
  const category = req.query.category as string;
  const search = req.query.q as string;
  const page = Math.max(1, parseInt(req.query.page as string, 10) || 1);
  const limit = Math.min(100, Math.max(1, parseInt(req.query.limit as string, 10) || 20));

  const now = new Date().getTime();

  let products = Array.from(db.products.values()).filter((p) => p.is_active);

  if (category && category !== 'ALL') {
    products = products.filter((p) => p.category.toLowerCase() === category.toLowerCase());
  }

  if (search) {
    const q = search.toLowerCase();
    products = products.filter(
      (p) => p.title.toLowerCase().includes(q) || p.description.toLowerCase().includes(q) || p.category.toLowerCase().includes(q)
    );
  }

  // Sort: Boosted/Featured products first, then newest
  products.sort((a, b) => {
    const aBoosted = a.is_featured || (a.boost_expires_at && new Date(a.boost_expires_at).getTime() > now);
    const bBoosted = b.is_featured || (b.boost_expires_at && new Date(b.boost_expires_at).getTime() > now);

    if (aBoosted && !bBoosted) return -1;
    if (!aBoosted && bBoosted) return 1;
    return new Date(b.created_at).getTime() - new Date(a.created_at).getTime();
  });

  const total = products.length;
  const paginated = products.slice((page - 1) * limit, page * limit).map((p) => {
    const seller = db.users.get(p.seller_user_id);
    const sellerInfo = Array.from(db.sellers.values()).find((s) => s.user_id === p.seller_user_id);
    const isCurrentlyBoosted = !!(p.is_featured || (p.boost_expires_at && new Date(p.boost_expires_at).getTime() > now));

    return {
      ...p,
      is_boosted: isCurrentlyBoosted,
      seller: seller
        ? {
            id: seller.id,
            name: seller.name,
            username: seller.username,
            avatar_url: seller.avatar_url,
            verification_status: seller.verification_status,
          }
        : null,
      seller_info: sellerInfo
        ? {
            business_name: sellerInfo.business_name,
            business_category: sellerInfo.business_category,
            rating_average: sellerInfo.rating_average,
            rating_count: sellerInfo.rating_count,
            mpesa_phone_number: sellerInfo.mpesa_phone_number,
          }
        : null,
    };
  });

  return sendSuccess(res, {
    products: paginated,
    pagination: {
      page,
      limit,
      total,
      total_pages: Math.ceil(total / limit),
    },
  });
});

// GET /api/marketplace/products/:id - Product detail
marketplaceRouter.get('/products/:id', (req: Request, res: Response) => {
  const prodId = parseInt(req.params.id, 10);
  if (isNaN(prodId)) return badRequest(res, 'Invalid product ID');

  const product = db.products.get(prodId);
  if (!product || !product.is_active) return notFound(res, 'Product not found');

  product.views_count = (product.views_count || 0) + 1;
  const seller = db.users.get(product.seller_user_id);
  const sellerInfo = Array.from(db.sellers.values()).find((s) => s.user_id === product.seller_user_id);

  return sendSuccess(res, {
    product: {
      ...product,
      seller: seller ? { id: seller.id, name: seller.name, username: seller.username, avatar_url: seller.avatar_url, verification_status: seller.verification_status } : null,
      seller_info: sellerInfo,
    },
  });
});

// POST /api/marketplace/products - Create product (enforcing package product limits)
marketplaceRouter.post('/products', authenticateToken, requireSeller, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const seller = Array.from(db.sellers.values()).find((s) => s.user_id === userId);

  if (!seller) {
    return sendError(res, 'You must register and pay for a seller package before adding products', 403);
  }

  // Count existing active products
  const currentCount = Array.from(db.products.values()).filter(
    (p) => p.seller_user_id === userId && p.is_active
  ).length;

  if (currentCount >= seller.products_limit) {
    return sendError(
      res,
      `Product quota reached (${currentCount}/${seller.products_limit}). Please upgrade your seller package to add more items.`,
      400
    );
  }

  const {
    title,
    description,
    price,
    category,
    stock_quantity = 1,
    location,
    delivery_options,
    images = [],
    business_page_id = null,
  } = req.body;

  if (!title || !price || !category) {
    return badRequest(res, 'Title, price, and category are required');
  }

  const prodId = db.nextProductId();
  const now = new Date().toISOString();

  const newProduct: Product = {
    id: prodId,
    seller_user_id: userId,
    business_page_id: business_page_id ? Number(business_page_id) : null,
    title,
    description: description || '',
    price: Number(price),
    currency: 'KES',
    category,
    stock_quantity: Number(stock_quantity) || 1,
    location: location || seller.physical_address || 'Nairobi, Kenya',
    delivery_options: delivery_options || 'Standard Delivery / Courier',
    views_count: 0,
    orders_count: 0,
    is_active: true,
    is_featured: false,
    boost_expires_at: null,
    images: Array.isArray(images) && images.length > 0 ? images : [
      'https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=800&auto=format&fit=crop&q=80',
    ],
    created_at: now,
    updated_at: now,
  };

  db.products.set(prodId, newProduct);

  return sendSuccessWithMessage(res, 'Product listed successfully on Connecta Marketplace', newProduct, 201);
});

// POST /api/marketplace/orders - Place an order
marketplaceRouter.post('/orders', authenticateToken, (req: AuthRequest, res: Response) => {
  const buyerId = req.user!.id;
  const {
    product_id,
    quantity = 1,
    delivery_address,
    delivery_phone,
    delivery_notes = '',
    payment_provider = 'MPESA',
  } = req.body;

  if (!product_id || !delivery_address || !delivery_phone) {
    return badRequest(res, 'Product ID, delivery address, and delivery phone are required');
  }

  const product = db.products.get(Number(product_id));
  if (!product || !product.is_active) return notFound(res, 'Product not found or unavailable');

  if (product.stock_quantity < Number(quantity)) {
    return badRequest(res, `Only ${product.stock_quantity} items available in stock`);
  }

  const orderId = db.nextOrderId();
  const now = new Date().toISOString();
  const subtotal = product.price * Number(quantity);
  const deliveryFee = 250.00; // Flat delivery fee KES 250
  const totalAmount = subtotal + deliveryFee;
  const orderNumber = `ORD-${Date.now()}-${orderId}`;

  const newOrder: Order = {
    id: orderId,
    order_number: orderNumber,
    buyer_user_id: buyerId,
    seller_user_id: product.seller_user_id,
    subtotal,
    delivery_fee: deliveryFee,
    total_amount: totalAmount,
    currency: 'KES',
    delivery_address,
    delivery_phone,
    delivery_notes,
    payment_status: 'PAID',
    order_status: 'CONFIRMED',
    created_at: now,
    updated_at: now,
    product,
  };

  db.orders.set(orderId, newOrder);

  // Decrement stock
  product.stock_quantity -= Number(quantity);
  product.orders_count = (product.orders_count || 0) + Number(quantity);

  // Record payment
  const paymentId = db.nextPaymentId();
  db.payments.set(paymentId, {
    id: paymentId,
    order_id: orderId,
    payment_for: 'ORDER',
    reference_id: orderId,
    provider: payment_provider.toUpperCase() as any,
    transaction_reference: `PAY-${orderNumber}`,
    amount: totalAmount,
    currency: 'KES',
    status: 'SUCCESS',
    paid_at: now,
    created_at: now,
  });

  // Notify seller
  const notifId = db.nextNotifId();
  db.notifications.set(notifId, {
    id: notifId,
    user_id: product.seller_user_id,
    actor_user_id: buyerId,
    type: 'ORDER',
    title: 'New Order Received! 🛍️',
    message: `New order for "${product.title}" (Total: KES ${totalAmount.toLocaleString()})`,
    entity_type: 'ORDER',
    entity_id: orderId,
    is_read: false,
    created_at: now,
  });

  return sendSuccess(res, {
    message: 'Order placed and paid successfully!',
    order: newOrder,
    payment_reference: `PAY-${orderNumber}`,
  }, 201);
});

// GET /api/marketplace/orders/my-orders - Current user's purchase orders
marketplaceRouter.get('/orders/my-orders', authenticateToken, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const list = Array.from(db.orders.values())
    .filter((o) => o.buyer_user_id === userId)
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
    .map((o) => ({
      ...o,
      seller: db.users.get(o.seller_user_id),
    }));

  return sendSuccess(res, { orders: list });
});
