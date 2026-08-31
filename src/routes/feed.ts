import { Router, Response } from 'express';
import { db } from '../db.js';
import { AuthenticatedRequest } from '../middleware/auth.js';
import { sendSuccess } from '../utils/response.js';

export const feedRouter = Router();

// GET /api/feed
feedRouter.get('', (req: AuthenticatedRequest, res: Response) => {
  const currentUserId = req.user!.user_id;
  const page = Math.max(1, parseInt(req.query.page as string, 10) || 1);
  const limit = Math.min(100, Math.max(1, parseInt(req.query.limit as string, 10) || 20));

  const followedUserIds = new Set(
    db.follows.filter(f => f.follower_id === currentUserId).map(f => f.following_id)
  );
  followedUserIds.add(currentUserId);

  const feedPosts = Array.from(db.posts.values())
    .filter(p => !p.is_deleted)
    .filter(p => {
      if (p.visibility === 'PUBLIC') return true;
      if (p.visibility === 'FRIENDS' && followedUserIds.has(p.user_id)) return true;
      if (p.user_id === currentUserId) return true;
      return false;
    })
    .sort((a, b) => {
      if (a.is_sponsored && !b.is_sponsored) return -1;
      if (!a.is_sponsored && b.is_sponsored) return 1;
      return new Date(b.created_at).getTime() - new Date(a.created_at).getTime();
    });

  const total = feedPosts.length;
  const total_pages = Math.ceil(total / limit);
  const offset = (page - 1) * limit;

  const paginated = feedPosts.slice(offset, offset + limit).map(p => {
    const user = db.users.get(p.user_id);
    const media = db.postMedia.get(p.id) || [];
    return {
      ...p,
      user: user
        ? {
            username: user.username,
            name: user.name,
            avatar_url: user.avatar_url,
            verification_status: user.verification_status,
          }
        : null,
      media,
    };
  });

  return sendSuccess(res, {
    posts: paginated,
    pagination: {
      page,
      limit,
      total,
      total_pages,
    },
  });
});
