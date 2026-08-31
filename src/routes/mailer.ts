import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';
import { sendEmail, generateOtpHtml } from '../utils/mailer.js';

export const mailerRouter = Router();

// POST /api/mailer/send-otp - Generate and dispatch OTP via GoMailer
mailerRouter.post('/send-otp', async (req: Request, res: Response) => {
  const { email, purpose = 'REGISTRATION', name = 'Member' } = req.body;
  if (!email) return badRequest(res, 'Email is required');

  // Generate 6-digit OTP
  const otp = Math.floor(100000 + Math.random() * 900000).toString();
  const now = new Date();
  const expiresAt = new Date(now.getTime() + 10 * 60 * 1000).toISOString(); // 10 mins

  db.otps.set(email.toLowerCase(), {
    email: email.toLowerCase(),
    otp,
    purpose: purpose.toUpperCase() as any,
    expires_at: expiresAt,
    created_at: now.toISOString(),
    is_verified: false,
  });

  const subjectMap: Record<string, string> = {
    REGISTRATION: '🔐 Connecta Registration Security Code',
    PASSWORD_RESET: '🔑 Password Reset Verification Code',
    LOGIN: '⚡ Two-Factor Authentication Login Code',
    TRANSACTION: '💳 Confirm Your Connecta Transaction',
  };

  const subject = subjectMap[purpose.toUpperCase()] || '🔐 Your Connecta Verification Code';
  const html = generateOtpHtml(otp, purpose.replace(/_/g, ' '), name);

  const result = await sendEmail({
    to: email,
    subject,
    category: 'OTP',
    html,
  });

  return sendSuccess(res, {
    message: `Verification code sent to ${email} via GoMailer`,
    expires_in_seconds: 600,
    email_log_id: result.log_id,
    preview_otp: process.env.NODE_ENV !== 'production' ? otp : undefined,
  });
});

// POST /api/mailer/verify-otp - Validate submitted OTP code
mailerRouter.post('/verify-otp', (req: Request, res: Response) => {
  const { email, otp } = req.body;
  if (!email || !otp) return badRequest(res, 'Email and OTP code are required');

  const record = db.otps.get(email.toLowerCase());
  if (!record) return badRequest(res, 'No OTP request found for this email. Request a new one.');

  if (new Date() > new Date(record.expires_at)) {
    db.otps.delete(email.toLowerCase());
    return badRequest(res, 'OTP code has expired. Please request a new code.');
  }

  if (record.otp !== String(otp).trim()) {
    return badRequest(res, 'Invalid verification code. Please check and try again.');
  }

  record.is_verified = true;

  // If user exists, mark email verified
  const user = Array.from(db.users.values()).find((u) => u.email.toLowerCase() === email.toLowerCase());
  if (user) {
    user.is_email_verified = true;
    user.updated_at = new Date().toISOString();
  }

  return sendSuccess(res, {
    message: 'OTP verified successfully! Identity confirmed.',
    verified: true,
    email: record.email,
    purpose: record.purpose,
  });
});

// GET /api/mailer/logs - View sent email templates and delivery status
mailerRouter.get('/logs', (_req: Request, res: Response) => {
  const logs = Array.from(db.emailLogs.values())
    .sort((a, b) => new Date(b.sent_at).getTime() - new Date(a.sent_at).getTime());
  return sendSuccess(res, { logs });
});

// POST /api/mailer/test-send - Test sending custom email
mailerRouter.post('/test-send', async (req: Request, res: Response) => {
  const { to, subject, html, category = 'NOTIFICATION' } = req.body;
  if (!to || !subject || !html) {
    return badRequest(res, 'To, subject, and html are required');
  }

  const result = await sendEmail({
    to,
    subject,
    category,
    html,
  });

  return sendSuccess(res, result);
});
