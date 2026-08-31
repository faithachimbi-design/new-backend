import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, requireAdmin, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';
import { sendEmail, generateVerificationApprovedHtml } from '../utils/mailer.js';

export const verificationRouter = Router();

// GET /api/verification/plans - List all available verification plans
verificationRouter.get('/plans', (_req: Request, res: Response) => {
  const plans = Array.from(db.verificationPlans.values()).filter((p) => p.is_active);
  return sendSuccess(res, { plans });
});

// GET /api/verification/my-status - Get current user verification badge status
verificationRouter.get('/my-status', authenticateToken, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const user = db.users.get(userId);
  if (!user) return notFound(res, 'User not found');

  const requests = Array.from(db.verificationRequests.values())
    .filter((r) => r.user_id === userId)
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());

  return sendSuccess(res, {
    verification_status: user.verification_status,
    is_verified: user.verification_status === 'VERIFIED',
    verified_at: user.verified_at || null,
    verification_expires_at: user.verification_expires_at || null,
    recent_requests: requests,
  });
});

// POST /api/verification/apply - Apply and pay for verified badge
verificationRouter.post('/apply', authenticateToken, async (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const user = db.users.get(userId);
  if (!user) return notFound(res, 'User not found');

  const {
    plan_id,
    identity_name,
    identity_document_type = 'NATIONAL_ID',
    identity_document_url = '',
    payment_provider = 'MPESA', // MPESA | CARD | BINANCE
    auto_approve = true, // for instant paid badge activation
  } = req.body;

  if (!plan_id) return badRequest(res, 'Plan ID is required');
  const plan = db.verificationPlans.get(Number(plan_id));
  if (!plan) return badRequest(res, 'Invalid verification plan');

  const now = new Date();
  const expiresAt = new Date(now.getTime() + plan.duration_days * 24 * 60 * 60 * 1000).toISOString();

  // Process payment
  const paymentId = db.nextPaymentId();
  const txRef = `VERIFY-PAY-${Date.now()}-${Math.floor(Math.random() * 1000)}`;

  db.payments.set(paymentId, {
    id: paymentId,
    payment_for: 'VERIFICATION_BADGE',
    reference_id: plan.id,
    provider: payment_provider.toUpperCase() as any,
    transaction_reference: txRef,
    amount: plan.price,
    currency: plan.currency,
    status: 'SUCCESS',
    paid_at: now.toISOString(),
    created_at: now.toISOString(),
  });

  const reqId = db.nextVReqId();
  const vReq: any = {
    id: reqId,
    user_id: userId,
    plan_id: plan.id,
    amount: plan.price,
    currency: plan.currency,
    status: auto_approve ? 'APPROVED' : 'PAID',
    identity_name: identity_name || user.name,
    identity_document_type,
    identity_document_url,
    reviewed_by: auto_approve ? 1 : null,
    reviewed_at: auto_approve ? now.toISOString() : null,
    created_at: now.toISOString(),
    updated_at: now.toISOString(),
    plan,
  };
  db.verificationRequests.set(reqId, vReq);

  if (auto_approve) {
    user.verification_status = 'VERIFIED';
    user.is_identity_verified = true;
    user.verified_at = now.toISOString();
    user.verification_expires_at = expiresAt;
    user.updated_at = now.toISOString();

    // Dispatch celebratory email
    await sendEmail({
      to: user.email,
      subject: `🎉 Congratulations! Your Verified Badge is Active (${plan.name})`,
      category: 'VERIFICATION',
      html: generateVerificationApprovedHtml(user.name, plan.name),
    });
  } else {
    user.verification_status = 'PENDING';
    user.updated_at = now.toISOString();
  }

  return sendSuccess(res, {
    message: auto_approve
      ? `Verification badge (${plan.name}) activated successfully!`
      : 'Verification application submitted and payment received. Under review.',
    request: vReq,
    verification_status: user.verification_status,
    verification_expires_at: user.verification_expires_at,
    payment_reference: txRef,
  }, 201);
});

// GET /api/verification/admin/requests - List all requests for moderation
verificationRouter.get('/admin/requests', authenticateToken, requireAdmin, (_req: AuthRequest, res: Response) => {
  const list = Array.from(db.verificationRequests.values()).map((r) => ({
    ...r,
    user: db.users.get(r.user_id),
    plan: db.verificationPlans.get(r.plan_id),
  }));
  return sendSuccess(res, { requests: list });
});
