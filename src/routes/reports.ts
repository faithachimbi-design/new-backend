import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, requireAdmin, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';

export const reportRouter = Router();

// POST /api/reports/submit - Submit a moderation report
reportRouter.post('/submit', authenticateToken, (req: AuthRequest, res: Response) => {
  const reporterId = req.user!.id;
  const { target_type, target_id, reason, details } = req.body;

  if (!target_type || !target_id || !reason) {
    return badRequest(res, 'target_type, target_id, and reason are required');
  }

  const validTypes = ['POST', 'COMMENT', 'USER', 'PRODUCT', 'SELLER', 'MESSAGE', 'PAGE'];
  const typeUpper = String(target_type).toUpperCase();
  if (!validTypes.includes(typeUpper)) {
    return badRequest(res, `Invalid target_type. Valid types: ${validTypes.join(', ')}`);
  }

  const rId = db.nextReportId();
  const newReport = {
    id: rId,
    reporter_user_id: reporterId,
    target_type: typeUpper as any,
    target_id: Number(target_id),
    reason,
    details: details || '',
    status: 'PENDING' as const,
    created_at: new Date().toISOString(),
  };

  db.reports.set(rId, newReport);

  return sendSuccess(res, {
    message: 'Report submitted successfully. Our trust & safety team will review it.',
    report: newReport,
  }, 201);
});

// GET /api/reports/list - Admin view of reports
reportRouter.get('/list', authenticateToken, requireAdmin, (req: AuthRequest, res: Response) => {
  const status = req.query.status as string;
  const list = Array.from(db.reports.values())
    .filter((r) => !status || r.status === status.toUpperCase())
    .map((r) => ({
      ...r,
      reporter: db.users.get(r.reporter_user_id),
    }));

  return sendSuccess(res, { reports: list });
});

// PATCH /api/reports/:id/resolve - Admin moderate report
reportRouter.patch('/:id/resolve', authenticateToken, requireAdmin, (req: AuthRequest, res: Response) => {
  const adminId = req.user!.id;
  const { id } = req.params;
  const { action, status } = req.body; // status: 'DISMISSED' | 'ACTION_TAKEN'

  const report = db.reports.get(Number(id));
  if (!report) return notFound(res, 'Report not found');

  report.status = status || 'ACTION_TAKEN';
  report.reviewed_by = adminId;
  report.reviewed_at = new Date().toISOString();

  // If action is to hide/ban
  if (action === 'DELETE_POST' && report.target_type === 'POST') {
    const post = db.posts.get(report.target_id);
    if (post) post.is_deleted = true;
  } else if (action === 'BAN_USER' && report.target_type === 'USER') {
    const user = db.users.get(report.target_id);
    if (user) user.status = 'BANNED';
  }

  return sendSuccess(res, { message: 'Report updated and moderation action executed', report });
});
