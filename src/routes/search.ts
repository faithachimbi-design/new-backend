import { Router, Response } from 'express';
import { db } from '../db.js';
import { AuthenticatedRequest } from '../middleware/auth.js';
import { sendSuccess } from '../utils/response.js';

export const searchRouter = Router();

// GET /api/search/users
searchRouter.get('/users', (req: AuthenticatedRequest, res: Response) => {
  const q = ((req.query.q as string) || '').toLowerCase().trim();
  const results = Array.from(db.users.values())
    .filter(u => u.status === 'ACTIVE')
    .filter(u => !q || u.username.toLowerCase().includes(q) || u.name.toLowerCase().includes(q) || u.email.toLowerCase().includes(q))
    .map(u => {
      const { password_hash, ...safe } = u;
      return safe;
    });

  return sendSuccess(res, { users: results, query: q });
});

// GET /api/search/posts
searchRouter.get('/posts', (req: AuthenticatedRequest, res: Response) => {
  const q = ((req.query.q as string) || '').toLowerCase().trim();
  const results = Array.from(db.posts.values())
    .filter(p => !p.is_deleted && p.visibility === 'PUBLIC')
    .filter(p => !q || p.content.toLowerCase().includes(q))
    .map(p => {
      const user = db.users.get(p.user_id);
      const media = db.postMedia.get(p.id) || [];
      return {
        ...p,
        user: user ? { username: user.username, name: user.name, avatar_url: user.avatar_url } : null,
        media,
      };
    });

  return sendSuccess(res, { posts: results, query: q });
});

// GET /api/search/products
searchRouter.get('/products', (req: AuthenticatedRequest, res: Response) => {
  const q = ((req.query.q as string) || '').toLowerCase().trim();
  const results = Array.from(db.products.values())
    .filter(p => p.is_active)
    .filter(p => !q || p.title.toLowerCase().includes(q) || p.description.toLowerCase().includes(q) || p.category.toLowerCase().includes(q));

  return sendSuccess(res, { products: results, query: q });
});

// GET /api/search/all
searchRouter.get('/all', (req: AuthenticatedRequest, res: Response) => {
  const q = ((req.query.q as string) || '').toLowerCase().trim();

  const users = Array.from(db.users.values())
    .filter(u => u.status === 'ACTIVE')
    .filter(u => !q || u.username.toLowerCase().includes(q) || u.name.toLowerCase().includes(q))
    .slice(0, 10)
    .map(u => {
      const { password_hash, ...safe } = u;
      return safe;
    });

  const posts = Array.from(db.posts.values())
    .filter(p => !p.is_deleted && p.visibility === 'PUBLIC')
    .filter(p => !q || p.content.toLowerCase().includes(q))
    .slice(0, 10);

  const products = Array.from(db.products.values())
    .filter(p => p.is_active)
    .filter(p => !q || p.title.toLowerCase().includes(q) || p.category.toLowerCase().includes(q))
    .slice(0, 10);

  return sendSuccess(res, {
    users,
    posts,
    products,
    query: q,
  });
});
