import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';

export const pageRouter = Router();

// GET /api/pages - List all business pages
pageRouter.get('/', (req: Request, res: Response) => {
  const category = req.query.category as string;
  const list = Array.from(db.businessPages.values())
    .filter((p) => p.is_active && (!category || p.category === category))
    .sort((a, b) => b.followers_count - a.followers_count);
  return sendSuccess(res, { pages: list });
});

// POST /api/pages - Create a new business page
pageRouter.post('/', authenticateToken, (req: AuthRequest, res: Response) => {
  const ownerId = req.user!.id;
  const {
    name,
    username,
    description,
    category,
    logo_url,
    cover_url,
    location,
    phone,
    website,
    opening_hours,
  } = req.body;

  if (!name || !username) {
    return badRequest(res, 'Page name and username are required');
  }

  const cleanUsername = String(username).toLowerCase().replace(/[^a-z0-9_]/g, '');
  const existing = Array.from(db.businessPages.values()).find((p) => p.username === cleanUsername);
  if (existing) {
    return badRequest(res, 'Page username already taken. Please choose another.');
  }

  const pageId = db.nextPageId();
  const newPage = {
    id: pageId,
    owner_user_id: ownerId,
    name,
    username: cleanUsername,
    description: description || '',
    category: category || 'Business',
    logo_url: logo_url || 'https://images.unsplash.com/photo-1563770660941-20978e870e26?w=400&auto=format&fit=crop&q=80',
    cover_url: cover_url || 'https://images.unsplash.com/photo-1451187580459-43490279c0fa?w=1200&auto=format&fit=crop&q=80',
    location: location || '',
    phone: phone || '',
    website: website || '',
    opening_hours: opening_hours || { monday_friday: '08:00 - 18:00', saturday: '09:00 - 16:00' },
    followers_count: 1,
    is_verified: false,
    is_active: true,
    created_at: new Date().toISOString(),
  };

  db.businessPages.set(pageId, newPage);

  return sendSuccess(res, { message: 'Business Page created successfully!', page: newPage }, 201);
});

// GET /api/pages/:id - Get business page details with products & posts
pageRouter.get('/:id', (req: Request, res: Response) => {
  const { id } = req.params;
  const page = db.businessPages.get(Number(id));
  if (!page) return notFound(res, 'Business page not found');

  const products = Array.from(db.products.values()).filter((p) => p.business_page_id === page.id && p.is_active);
  const posts = Array.from(db.posts.values()).filter((p) => p.business_page_id === page.id && !p.is_deleted);
  const owner = db.users.get(page.owner_user_id);

  return sendSuccess(res, {
    page,
    owner: owner ? { id: owner.id, name: owner.name, avatar_url: owner.avatar_url } : null,
    products,
    posts,
  });
});

// POST /api/pages/:id/follow - Follow or unfollow business page
pageRouter.post('/:id/follow', authenticateToken, (req: AuthRequest, res: Response) => {
  const { id } = req.params;
  const page = db.businessPages.get(Number(id));
  if (!page) return notFound(res, 'Business page not found');

  page.followers_count += 1;
  return sendSuccess(res, { message: `You are now following ${page.name}`, followers_count: page.followers_count });
});
