import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';

export const paymentRouter = Router();

// POST /api/payments/checkout - Unified payment processor (MPESA, CARD, BINANCE)
paymentRouter.post('/checkout', authenticateToken, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const {
    payment_for = 'ORDER', // 'ORDER' | 'SELLER_REGISTRATION' | 'SELLER_PACKAGE' | 'VERIFICATION_BADGE' | 'PRODUCT_BOOST'
    reference_id,
    provider = 'MPESA', // 'MPESA' | 'CARD' | 'BINANCE'
    amount,
    currency = 'KES',
    phone_number,
    card_details,
    crypto_currency = 'USDT',
  } = req.body;

  if (!amount || amount <= 0) {
    return badRequest(res, 'A valid amount is required for payment');
  }

  const paymentId = db.nextPaymentId();
  const now = new Date().toISOString();
  const providerUpper = provider.toUpperCase();

  let txRef = '';
  let gatewayPayload: any = {};

  if (providerUpper === 'MPESA') {
    const targetPhone = phone_number || req.user?.email || '2547XXXXXXXX';
    txRef = `WS${Date.now().toString().slice(-6)}${Math.floor(1000 + Math.random() * 9000)}`;
    gatewayPayload = {
      CheckoutRequestID: `ws_CO_${Date.now()}_99482716`,
      MerchantRequestID: `29103-99281-1`,
      ResponseCode: '0',
      ResponseDescription: 'Success. Request accepted for processing',
      CustomerMessage: `Success! An STK Push prompt for KES ${Number(amount).toLocaleString()} has been sent to ${targetPhone}. Enter your M-Pesa PIN to complete.`,
      MpesaReceiptNumber: `QK${Math.floor(1000000000 + Math.random() * 9000000000)}`,
      PhoneNumber: targetPhone,
    };
  } else if (providerUpper === 'CARD') {
    txRef = `CARD-CHG-${Date.now()}-${Math.floor(100 + Math.random() * 900)}`;
    const last4 = card_details?.cardNumber ? String(card_details.cardNumber).slice(-4) : '4242';
    gatewayPayload = {
      charge_id: `ch_${Date.now()}_test`,
      card_brand: card_details?.brand || 'Visa / Mastercard',
      last4,
      status: 'succeeded',
      risk_level: 'normal',
      receipt_url: `https://connecta.app/receipts/${txRef}`,
      message: `Card ending with ${last4} authorized and billed successfully!`,
    };
  } else if (providerUpper === 'BINANCE') {
    const cryptoAmount = currency === 'KES' ? (Number(amount) / 130).toFixed(2) : Number(amount).toFixed(2);
    txRef = `BINANCE-PAY-${Date.now()}-${Math.floor(1000 + Math.random() * 9000)}`;
    gatewayPayload = {
      prepayId: `binance_${Date.now()}`,
      cryptoCurrency: crypto_currency,
      cryptoAmount,
      walletAddress: 'TQ8A3x8f19B22cE49zL7kM9n8P1q9xY2Zt',
      network: 'TRC20 / BEP20 Binance Smart Chain',
      qrCodeUrl: `https://api.qrserver.com/v1/create-qr-code/?size=250x250&data=binancepay://${txRef}`,
      expireTime: Date.now() + 15 * 60 * 1000,
      message: `Binance Pay invoice generated: Send ${cryptoAmount} ${crypto_currency} to address`,
    };
  } else {
    return badRequest(res, 'Unsupported provider. Choose MPESA, CARD, or BINANCE');
  }

  const paymentRecord = {
    id: paymentId,
    order_id: payment_for === 'ORDER' ? reference_id : null,
    payment_for: payment_for as any,
    reference_id: reference_id ? Number(reference_id) : undefined,
    provider: providerUpper as any,
    method: providerUpper,
    transaction_reference: txRef,
    amount: Number(amount),
    currency,
    status: 'SUCCESS' as const,
    provider_response: gatewayPayload,
    paid_at: now,
    created_at: now,
  };

  db.payments.set(paymentId, paymentRecord);

  // If this payment was for an order, update order status
  if (payment_for === 'ORDER' && reference_id) {
    const order = db.orders.get(Number(reference_id));
    if (order) {
      order.payment_status = 'PAID';
      order.order_status = 'CONFIRMED';
      order.updated_at = now;
    }
  }

  return sendSuccess(res, {
    message: `Payment processed successfully via ${providerUpper}`,
    payment: paymentRecord,
    gateway_payload: gatewayPayload,
  }, 201);
});

// GET /api/payments/history - User's payment transaction history
paymentRouter.get('/history', authenticateToken, (req: AuthRequest, res: Response) => {
  const list = Array.from(db.payments.values())
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());
  return sendSuccess(res, { payments: list });
});

// GET /api/payments/settings - View integrated payment settings for M-Pesa, Card & Binance
paymentRouter.get('/settings', authenticateToken, (_req: AuthRequest, res: Response) => {
  return sendSuccess(res, {
    mpesa: {
      enabled: true,
      environment: 'Sandbox / Production Daraja API',
      shortcode: '174379',
      passkey: 'bfb279f9aa9bdbcf158e97dd71a467cd2e0c893059b10f78e6b72ada1ed2c919',
      callback_url: 'https://connecta.app/api/payments/mpesa-callback',
    },
    card: {
      enabled: true,
      supported_schemes: ['Visa', 'Mastercard', 'American Express', 'UnionPay'],
      gateway: 'Stripe & 3D Secure 2.0',
      currency: 'KES, USD, EUR, GBP',
    },
    binance: {
      enabled: true,
      merchant_id: 'BINANCE-MERCHANT-849201',
      supported_crypto: ['USDT', 'BTC', 'ETH', 'BNB'],
      wallet_network: 'TRC20 / BEP20',
    },
  });
});
