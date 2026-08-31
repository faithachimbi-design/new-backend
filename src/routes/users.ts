import { Router, Response } from 'express';
import bcrypt from 'bcryptjs';
import { db } from '../db.js';
import { AuthenticatedRequest } from '../middleware/auth.js';
import { sendSuccess, sendSuccessWithMessage, badRequest, notFound, unauthorized } from '../utils/response.js';

export const usersRouter = Router();

// GET /api/users/me
usersRouter.get('/me', (req: AuthenticatedRequest, res: Response) => {
  const userId = req.user!.user_id;
  const user = db.users.get(userId);

  if (!user) {
    return notFound(res, 'User not found');
  }

  const profile = db.profiles.get(userId);
  const privacy = db.privacies.get(userId);

  const { password_hash, ...safeUser } = user;

  return sendSuccess(res, {
    ...safeUser,
    profile: profile || null,
    privacy: privacy || null,
  });
});

// GET /api/users/me/debug
usersRouter.get('/me/debug', (req: AuthenticatedRequest, res: Response) => {
  const userId = req.user!.user_id;
  const user = db.users.get(userId);
  return sendSuccess(res, {
    token_claims: req.user,
    user: user ? { id: user.id, username: user.username, email: user.email, status: user.status } : null,
    server_time: new Date().toISOString(),
  });
});

// PUT /api/users/me
usersRouter.put('/me', (req: AuthenticatedRequest, res: Response) => {
  const userId = req.user!.user_id;
  const user = db.users.get(userId);

  if (!user) {
    return notFound(res, 'User not found');
  }

  const { name, phone, avatar_url, cover_url, bio, education, work, location, website, interests } = req.body;

  if (name !== undefined) user.name = name;
  if (phone !== undefined) user.phone = phone;
  if (avatar_url !== undefined) user.avatar_url = avatar_url;
  if (cover_url !== undefined) user.cover_url = cover_url;
  user.updated_at = new Date().toISOString();

  let profile = db.profiles.get(userId);
  if (!profile) {
    profile = { user_id: userId, created_at: user.created_at, updated_at: user.updated_at };
    db.profiles.set(userId, profile);
  }

  if (bio !== undefined) profile.bio = bio;
  if (education !== undefined) profile.education = education;
  if (work !== undefined) profile.work = work;
  if (location !== undefined) profile.location = location;
  if (website !== undefined) profile.website = website;
  if (interests !== undefined) profile.interests = interests;
  profile.updated_at = user.updated_at;

  const { password_hash, ...safeUser } = user;
  return sendSuccessWithMessage(res, 'Profile updated successfully', {
    ...safeUser,
    profile,
  });
});

// PUT /api/users/me/password
usersRouter.put('/me/password', (req: AuthenticatedRequest, res: Response) => {
  const userId = req.user!.user_id;
  const user = db.users.get(userId);

  if (!user) {
    return notFound(res, 'User not found');
  }

  const { current_password, new_password } = req.body;

  if (!current_password || !new_password) {
    return badRequest(res, 'Current password and new password are required');
  }

  if (new_password.length < 6) {
    return badRequest(res, 'New password must be at least 6 characters');
  }

  const matches = bcrypt.compareSync(current_password, user.password_hash);
  if (!matches) {
    return badRequest(res, 'Incorrect current password');
  }

  user.password_hash = bcrypt.hashSync(new_password, 10);
  user.updated_at = new Date().toISOString();

  return sendSuccessWithMessage(res, 'Password changed successfully');
});

// GET /api/users/:id
usersRouter.get('/:id', (req: AuthenticatedRequest, res: Response) => {
  const targetId = parseInt(req.params.id, 10);
  if (isNaN(targetId)) {
    return badRequest(res, 'Invalid user ID');
  }

  const user = db.users.get(targetId);
  if (!user || user.status === 'BANNED') {
    return notFound(res, 'User not found');
  }

  const currentUserId = req.user!.user_id;
  const isFollowing = db.follows.some(f => f.follower_id === currentUserId && f.following_id === targetId);
  const profile = db.profiles.get(targetId);

  const { password_hash, ...safeUser } = user;

  return sendSuccess(res, {
    ...safeUser,
    profile: profile || null,
    is_following: isFollowing,
  });
});

// POST /api/users/:id/follow
usersRouter.post('/:id/follow', (req: AuthenticatedRequest, res: Response) => {
  const currentUserId = req.user!.user_id;
  const targetId = parseInt(req.params.id, 10);

  if (isNaN(targetId) || targetId === currentUserId) {
    return badRequest(res, 'Cannot follow yourself or invalid user ID');
  }

  const targetUser = db.users.get(targetId);
  const currentUser = db.users.get(currentUserId);
  if (!targetUser || !currentUser) {
    return notFound(res, 'User not found');
  }

  const already = db.follows.some(f => f.follower_id === currentUserId && f.following_id === targetId);
  if (!already) {
    db.follows.push({
      id: db.follows.length + 1,
      follower_id: currentUserId,
      following_id: targetId,
      created_at: new Date().toISOString(),
    });
    targetUser.followers_count++;
    currentUser.following_count++;

    // Add notification
    const notifId = db.nextNotifId();
    db.notifications.set(notifId, {
      id: notifId,
      user_id: targetId,
      actor_user_id: currentUserId,
      type: 'FOLLOW',
      title: 'New Follower',
      message: `${currentUser.name} started following you.`,
      entity_type: 'USER',
      entity_id: currentUserId,
      is_read: false,
      created_at: new Date().toISOString(),
    });
  }

  return sendSuccessWithMessage(res, 'User followed successfully', {
    following_id: targetId,
    followers_count: targetUser.followers_count,
  });
});

// DELETE /api/users/:id/follow
usersRouter.delete('/:id/follow', (req: AuthenticatedRequest, res: Response) => {
  const currentUserId = req.user!.user_id;
  const targetId = parseInt(req.params.id, 10);

  if (isNaN(targetId)) {
    return badRequest(res, 'Invalid user ID');
  }

  const targetUser = db.users.get(targetId);
  const currentUser = db.users.get(currentUserId);

  const idx = db.follows.findIndex(f => f.follower_id === currentUserId && f.following_id === targetId);
  if (idx !== -1) {
    db.follows.splice(idx, 1);
    if (targetUser && targetUser.followers_count > 0) targetUser.followers_count--;
    if (currentUser && currentUser.following_count > 0) currentUser.following_count--;
  }

  return sendSuccessWithMessage(res, 'User unfollowed successfully', {
    following_id: targetId,
    followers_count: targetUser ? targetUser.followers_count : 0,
  });
});

// GET /api/users/:id/followers
usersRouter.get('/:id/followers', (req: AuthenticatedRequest, res: Response) => {
  const targetId = parseInt(req.params.id, 10);
  if (isNaN(targetId)) {
    return badRequest(res, 'Invalid user ID');
  }

  const followers = db.follows
    .filter(f => f.following_id === targetId)
    .map(f => {
      const u = db.users.get(f.follower_id);
      if (!u) return null;
      const { password_hash, ...safe } = u;
      return { ...safe, followed_at: f.created_at };
    })
    .filter(Boolean);

  return sendSuccess(res, {
    followers,
    total: followers.length,
  });
});

// GET /api/users/:id/following
usersRouter.get('/:id/following', (req: AuthenticatedRequest, res: Response) => {
  const targetId = parseInt(req.params.id, 10);
  if (isNaN(targetId)) {
    return badRequest(res, 'Invalid user ID');
  }

  const following = db.follows
    .filter(f => f.follower_id === targetId)
    .map(f => {
      const u = db.users.get(f.following_id);
      if (!u) return null;
      const { password_hash, ...safe } = u;
      return { ...safe, followed_at: f.created_at };
    })
    .filter(Boolean);

  return sendSuccess(res, {
    following,
    total: following.length,
  });
});
