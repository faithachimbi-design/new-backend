import { Router, Response } from 'express';
import { db } from '../db.js';
import { AuthenticatedRequest } from '../middleware/auth.js';
import { sendSuccess, sendSuccessWithMessage, badRequest, notFound } from '../utils/response.js';

export const adminRouter = Router();

// GET /api/admin/users
adminRouter.get('/users', (req: AuthenticatedRequest, res: Response) => {
  const users = Array.from(db.users.values()).map(u => {
    const { password_hash, ...safe } = u;
    return safe;
  });

  return sendSuccess(res, {
    users,
    pagination: {
      page: 1,
      limit: users.length,
      total: users.length,
      total_pages: 1,
    },
  });
});

// PUT /api/admin/users/:id/suspend
adminRouter.put('/users/:id/suspend', (req: AuthenticatedRequest, res: Response) => {
  const userId = parseInt(req.params.id, 10);
  const user = db.users.get(userId);
  if (!user) return notFound(res, 'User not found');

  user.status = 'SUSPENDED';
  user.updated_at = new Date().toISOString();

  return sendSuccessWithMessage(res, 'User suspended', { user_id: userId });
});

// PUT /api/admin/users/:id/ban
adminRouter.put('/users/:id/ban', (req: AuthenticatedRequest, res: Response) => {
  const userId = parseInt(req.params.id, 10);
  const user = db.users.get(userId);
  if (!user) return notFound(res, 'User not found');

  user.status = 'BANNED';
  user.updated_at = new Date().toISOString();

  return sendSuccessWithMessage(res, 'User banned', { user_id: userId });
});

// PUT /api/admin/users/:id/activate
adminRouter.put('/users/:id/activate', (req: AuthenticatedRequest, res: Response) => {
  const userId = parseInt(req.params.id, 10);
  const user = db.users.get(userId);
  if (!user) return notFound(res, 'User not found');

  user.status = 'ACTIVE';
  user.updated_at = new Date().toISOString();

  return sendSuccessWithMessage(res, 'User activated', { user_id: userId });
});

// GET /api/admin/posts
adminRouter.get('/posts', (req: AuthenticatedRequest, res: Response) => {
  const posts = Array.from(db.posts.values()).map(p => {
    const user = db.users.get(p.user_id);
    return {
      ...p,
      user: user ? { username: user.username, name: user.name } : null,
    };
  });

  return sendSuccess(res, {
    posts,
    pagination: {
      page: 1,
      limit: posts.length,
      total: posts.length,
      total_pages: 1,
    },
  });
});

// DELETE /api/admin/posts/:id
adminRouter.delete('/posts/:id', (req: AuthenticatedRequest, res: Response) => {
  const postId = parseInt(req.params.id, 10);
  const post = db.posts.get(postId);
  if (!post) return notFound(res, 'Post not found');

  post.is_deleted = true;
  post.updated_at = new Date().toISOString();

  return sendSuccessWithMessage(res, 'Post deleted', { post_id: postId });
});

// GET /api/admin/reports
adminRouter.get('/reports', (req: AuthenticatedRequest, res: Response) => {
  const reports = Array.from(db.reports.values());
  return sendSuccess(res, {
    reports,
    pagination: {
      page: 1,
      limit: reports.length,
      total: reports.length,
      total_pages: 1,
    },
  });
});

// PUT /api/admin/reports/:id/resolve
adminRouter.put('/reports/:id/resolve', (req: AuthenticatedRequest, res: Response) => {
  const reportId = parseInt(req.params.id, 10);
  const report = db.reports.get(reportId);
  if (report) {
    report.status = 'ACTION_TAKEN';
    report.reviewed_at = new Date().toISOString();
    report.reviewed_by = req.user?.id;
  }
  return sendSuccessWithMessage(res, 'Report resolved', { report_id: reportId });
});

// GET /api/admin/stats
adminRouter.get('/stats', (req: AuthenticatedRequest, res: Response) => {
  const totalRevenue = Array.from(db.orders.values())
    .filter(o => o.order_status === 'DELIVERED' || o.payment_status === 'PAID')
    .reduce((sum, o) => sum + (o.total_amount || 0), 0);

  return sendSuccess(res, {
    total_users: db.users.size,
    total_posts: Array.from(db.posts.values()).filter(p => !p.is_deleted).length,
    total_products: db.products.size,
    total_orders: db.orders.size,
    total_revenue: totalRevenue,
    active_conversations: db.conversations.size,
  });
});

// GET /api/admin/health
adminRouter.get('/health', (req: AuthenticatedRequest, res: Response) => {
  return sendSuccess(res, {
    status: 'healthy',
    services: {
      database: 'connected (in-memory mock)',
      redis: 'connected (in-memory mock)',
      websockets: 'active',
      storage: 'ready',
    },
    uptime: process.uptime(),
    timestamp: new Date().toISOString(),
  });
});
