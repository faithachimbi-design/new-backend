import { Request, Response, NextFunction } from 'express';
import { verifyToken, TokenPayload } from '../utils/jwt.js';
import { unauthorized, forbidden } from '../utils/response.js';
import { db } from '../db.js';

export interface UserSessionPayload {
  id: number;
  user_id: number;
  username: string;
  email: string;
  name?: string;
  account_type: 'REGULAR' | 'SELLER' | 'BUSINESS' | 'ADMIN';
  avatar_url?: string;
}

export interface AuthenticatedRequest extends Request {
  user?: UserSessionPayload;
}

export type AuthRequest = AuthenticatedRequest;

export function authMiddleware(req: AuthenticatedRequest, res: Response, next: NextFunction) {
  const authHeader = req.headers.authorization;

  if (!authHeader || !authHeader.startsWith('Bearer ')) {
    return unauthorized(res, 'Authorization header required');
  }

  const token = authHeader.substring(7).trim();
  if (!token) {
    return unauthorized(res, 'Invalid authorization format');
  }

  const payload = verifyToken(token);
  if (!payload) {
    return unauthorized(res, 'Invalid or expired token');
  }

  const user = db.users.get(payload.user_id);
  if (!user || user.status === 'BANNED' || user.status === 'DEACTIVATED') {
    return unauthorized(res, 'User account not accessible');
  }

  req.user = {
    id: payload.user_id,
    user_id: payload.user_id,
    username: payload.username,
    email: payload.email,
    name: user.name,
    account_type: user.account_type as any,
    avatar_url: user.avatar_url,
  };
  next();
}

export const authenticateToken = authMiddleware;

export function adminAuthMiddleware(req: AuthenticatedRequest, res: Response, next: NextFunction) {
  authMiddleware(req, res, () => {
    const user = req.user ? db.users.get(req.user.id) : null;
    if (!user || user.account_type !== 'ADMIN') {
      return forbidden(res, 'Admin privileges required');
    }
    next();
  });
}

export const requireAdmin = adminAuthMiddleware;

export function sellerAuthMiddleware(req: AuthenticatedRequest, res: Response, next: NextFunction) {
  authMiddleware(req, res, () => {
    const user = req.user ? db.users.get(req.user.id) : null;
    if (!user || (user.account_type !== 'SELLER' && user.account_type !== 'ADMIN')) {
      return forbidden(res, 'Seller privileges required');
    }
    next();
  });
}

export const requireSeller = sellerAuthMiddleware;
