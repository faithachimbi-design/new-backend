import { Router, Request, Response } from 'express';
import bcrypt from 'bcryptjs';
import { db } from '../db.js';
import { generateTokenPair, generateAccessToken, verifyToken, revokeToken, removeRefreshToken, refreshTokenStore } from '../utils/jwt.js';
import { sendSuccess, sendSuccessWithMessage, badRequest, unauthorized, internalServerError } from '../utils/response.js';
import { User, UserProfile, UserPrivacy } from '../types.js';

export const authRouter = Router();

// POST /api/auth/register
authRouter.post('/register', (req: Request, res: Response) => {
  const { username, name, email, phone, password } = req.body;

  if (!username || !name || !email || !password) {
    return badRequest(res, 'Username, name, email, and password are required');
  }

  if (password.length < 6) {
    return badRequest(res, 'Password must be at least 6 characters');
  }

  // Check if exists
  for (const [, user] of db.users) {
    if (user.email.toLowerCase() === email.toLowerCase() || user.username.toLowerCase() === username.toLowerCase()) {
      return badRequest(res, 'User with this email or username already exists');
    }
  }

  const password_hash = bcrypt.hashSync(password, 10);
  const now = new Date().toISOString();
  const userId = db.nextUserId();

  const newUser: User = {
    id: userId,
    username,
    name,
    email,
    phone: phone || undefined,
    password_hash,
    account_type: 'REGULAR',
    status: 'ACTIVE',
    is_email_verified: true,
    is_phone_verified: false,
    is_identity_verified: false,
    verification_status: 'NONE',
    posts_count: 0,
    followers_count: 0,
    following_count: 0,
    friends_count: 0,
    created_at: now,
    updated_at: now,
  };

  db.users.set(userId, newUser);

  const profile: UserProfile = {
    user_id: userId,
    bio: '',
    created_at: now,
    updated_at: now,
  };
  db.profiles.set(userId, profile);

  const privacy: UserPrivacy = {
    user_id: userId,
    profile_visibility: 'PUBLIC',
    message_permission: 'EVERYONE',
    friend_request_permission: 'EVERYONE',
    show_email: true,
    show_phone: false,
    show_last_seen: true,
  };
  db.privacies.set(userId, privacy);

  const tokens = generateTokenPair(userId, username, email, newUser.account_type);

  return sendSuccess(res, {
    user: {
      id: userId,
      username: newUser.username,
      name: newUser.name,
      email: newUser.email,
      account_type: newUser.account_type,
    },
    access_token: tokens.accessToken,
    refresh_token: tokens.refreshToken,
    token_type: 'Bearer',
    expires_in: 86400,
  });
});

// POST /api/auth/login
authRouter.post('/login', (req: Request, res: Response) => {
  const { email, password } = req.body;

  if (!email || !password) {
    return badRequest(res, 'Email and password are required');
  }

  let matchedUser: User | null = null;
  for (const [, user] of db.users) {
    if (user.email.toLowerCase() === email.toLowerCase() || user.username.toLowerCase() === email.toLowerCase()) {
      matchedUser = user;
      break;
    }
  }

  if (!matchedUser) {
    return unauthorized(res, 'Invalid email or password');
  }

  if (matchedUser.status === 'BANNED' || matchedUser.status === 'DEACTIVATED') {
    return unauthorized(res, `Account ${matchedUser.status.toLowerCase()}. Please contact support.`);
  }

  const isValid = bcrypt.compareSync(password, matchedUser.password_hash);
  if (!isValid) {
    return unauthorized(res, 'Invalid email or password');
  }

  matchedUser.last_seen_at = new Date().toISOString();

  const tokens = generateTokenPair(matchedUser.id, matchedUser.username, matchedUser.email, matchedUser.account_type);

  return sendSuccess(res, {
    user: {
      id: matchedUser.id,
      username: matchedUser.username,
      name: matchedUser.name,
      email: matchedUser.email,
      phone: matchedUser.phone,
      account_type: matchedUser.account_type,
      status: matchedUser.status,
      avatar_url: matchedUser.avatar_url,
      cover_url: matchedUser.cover_url,
      is_email_verified: matchedUser.is_email_verified,
      is_phone_verified: matchedUser.is_phone_verified,
      verification_status: matchedUser.verification_status,
      last_seen_at: matchedUser.last_seen_at,
      posts_count: matchedUser.posts_count,
      followers_count: matchedUser.followers_count,
      following_count: matchedUser.following_count,
      friends_count: matchedUser.friends_count,
      created_at: matchedUser.created_at,
      updated_at: matchedUser.updated_at,
    },
    access_token: tokens.accessToken,
    refresh_token: tokens.refreshToken,
    token_type: 'Bearer',
    expires_in: 86400,
  });
});

// POST /api/auth/refresh
authRouter.post('/refresh', (req: Request, res: Response) => {
  const { refresh_token } = req.body;

  if (!refresh_token) {
    return badRequest(res, 'Refresh token required');
  }

  const payload = verifyToken(refresh_token);
  if (!payload) {
    return unauthorized(res, 'Invalid refresh token');
  }

  const storedUserId = refreshTokenStore.get(refresh_token);
  if (!storedUserId || storedUserId !== payload.user_id) {
    return unauthorized(res, 'Invalid or expired refresh token');
  }

  const user = db.users.get(payload.user_id);
  if (!user) {
    return unauthorized(res, 'User not found');
  }

  const accessToken = generateAccessToken(user.id, user.username, user.email, user.account_type);

  return sendSuccess(res, {
    access_token: accessToken,
    token_type: 'Bearer',
    expires_in: 86400,
  });
});

// POST /api/auth/logout
authRouter.post('/logout', (req: Request, res: Response) => {
  const authHeader = req.headers.authorization;
  if (authHeader && authHeader.startsWith('Bearer ')) {
    const token = authHeader.substring(7).trim();
    revokeToken(token);
  }

  const { refresh_token } = req.body || {};
  if (refresh_token) {
    removeRefreshToken(refresh_token);
  }

  return sendSuccessWithMessage(res, 'Logged out successfully');
});
