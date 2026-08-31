import { Router, Response } from 'express';
import { db } from '../db.js';
import { AuthenticatedRequest } from '../middleware/auth.js';
import { sendSuccess, sendSuccessWithMessage, badRequest } from '../utils/response.js';

export const notificationsRouter = Router();

// GET /api/notifications
notificationsRouter.get('', (req: AuthenticatedRequest, res: Response) => {
  const currentUserId = req.user!.user_id;
  const page = Math.max(1, parseInt(req.query.page as string, 10) || 1);
  const limit = Math.min(100, Math.max(1, parseInt(req.query.limit as string, 10) || 20));

  const notifs = Array.from(db.notifications.values())
    .filter(n => n.user_id === currentUserId)
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());

  const total = notifs.length;
  const offset = (page - 1) * limit;
  const paginated = notifs.slice(offset, offset + limit).map(n => {
    const actor = n.actor_user_id ? db.users.get(n.actor_user_id) : null;
    return {
      ...n,
      actor: actor ? { id: actor.id, username: actor.username, name: actor.name, avatar_url: actor.avatar_url } : null,
    };
  });

  return sendSuccess(res, {
    notifications: paginated,
    pagination: {
      page,
      limit,
      total,
      total_pages: Math.ceil(total / limit),
    },
  });
});

// GET /api/notifications/unread-count
notificationsRouter.get('/unread-count', (req: AuthenticatedRequest, res: Response) => {
  const currentUserId = req.user!.user_id;
  const unread_count = Array.from(db.notifications.values()).filter(n => n.user_id === currentUserId && !n.is_read).length;
  return sendSuccess(res, { unread_count });
});

// PUT /api/notifications/:id/read
notificationsRouter.put('/:id/read', (req: AuthenticatedRequest, res: Response) => {
  const notifId = parseInt(req.params.id, 10);
  const notif = db.notifications.get(notifId);
  if (notif && notif.user_id === req.user!.user_id) {
    notif.is_read = true;
  }
  return sendSuccessWithMessage(res, 'Notification marked as read', { id: notifId });
});

// PUT /api/notifications/read-all
notificationsRouter.put('/read-all', (req: AuthenticatedRequest, res: Response) => {
  const currentUserId = req.user!.user_id;
  for (const [, n] of db.notifications) {
    if (n.user_id === currentUserId) {
      n.is_read = true;
    }
  }
  return sendSuccessWithMessage(res, 'All notifications marked as read');
});

// DELETE /api/notifications/:id
notificationsRouter.delete('/:id', (req: AuthenticatedRequest, res: Response) => {
  const notifId = parseInt(req.params.id, 10);
  const notif = db.notifications.get(notifId);
  if (notif && notif.user_id === req.user!.user_id) {
    db.notifications.delete(notifId);
  }
  return sendSuccessWithMessage(res, 'Notification deleted', { id: notifId });
});
