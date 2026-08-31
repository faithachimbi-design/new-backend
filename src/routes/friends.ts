import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';

export const friendRouter = Router();

// POST /api/friendships/request - Send a friend request
friendRouter.post('/request', authenticateToken, (req: AuthRequest, res: Response) => {
  const requesterId = req.user!.id;
  const { addressee_id } = req.body;

  if (!addressee_id) return badRequest(res, 'Target user ID (addressee_id) is required');
  if (requesterId === Number(addressee_id)) {
    return badRequest(res, 'You cannot send a friend request to yourself');
  }

  const targetUser = db.users.get(Number(addressee_id));
  if (!targetUser) return notFound(res, 'Target user not found');

  // Check if blocked
  const isBlocked = Array.from(db.blocks.values()).some(
    (b) => (b.blocker_id === requesterId && b.blocked_id === Number(addressee_id)) ||
           (b.blocker_id === Number(addressee_id) && b.blocked_id === requesterId)
  );
  if (isBlocked) return sendError(res, 'Action blocked', 403);

  // Check existing friendship
  let existing = Array.from(db.friendships.values()).find(
    (f) => (f.requester_id === requesterId && f.addressee_id === Number(addressee_id)) ||
           (f.requester_id === Number(addressee_id) && f.addressee_id === requesterId)
  );

  const now = new Date().toISOString();

  if (existing) {
    if (existing.status === 'ACCEPTED') {
      return badRequest(res, 'You are already friends with this user');
    }
    existing.status = 'PENDING';
    existing.requester_id = requesterId;
    existing.addressee_id = Number(addressee_id);
    existing.updated_at = now;
    return sendSuccess(res, { message: 'Friend request sent', friendship: existing });
  }

  const fId = db.nextFriendId();
  const newFriendship = {
    id: fId,
    requester_id: requesterId,
    addressee_id: Number(addressee_id),
    status: 'PENDING' as const,
    created_at: now,
    updated_at: now,
  };
  db.friendships.set(fId, newFriendship);

  // Create notification
  const nId = db.nextNotifId();
  db.notifications.set(nId, {
    id: nId,
    user_id: Number(addressee_id),
    actor_user_id: requesterId,
    type: 'FRIEND_REQUEST',
    entity_type: 'USER',
    entity_id: requesterId,
    title: 'New Friend Request',
    message: `${req.user?.name || 'Someone'} sent you a friend request`,
    is_read: false,
    created_at: now,
  });

  return sendSuccess(res, { message: 'Friend request sent successfully', friendship: newFriendship }, 201);
});

// POST /api/friendships/respond - Accept or decline friend request
friendRouter.post('/respond', authenticateToken, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const { friendship_id, action } = req.body; // action: 'ACCEPT' | 'DECLINE'

  if (!friendship_id || !action) {
    return badRequest(res, 'friendship_id and action (ACCEPT / DECLINE) are required');
  }

  const friendship = db.friendships.get(Number(friendship_id));
  if (!friendship) return notFound(res, 'Friend request not found');

  if (friendship.addressee_id !== userId) {
    return sendError(res, 'Only the recipient can respond to this friend request', 403);
  }

  const now = new Date().toISOString();
  if (action.toUpperCase() === 'ACCEPT') {
    friendship.status = 'ACCEPTED';
    friendship.updated_at = now;

    // Update friend counts for both users
    const u1 = db.users.get(friendship.requester_id);
    const u2 = db.users.get(friendship.addressee_id);
    if (u1) u1.friends_count = (u1.friends_count || 0) + 1;
    if (u2) u2.friends_count = (u2.friends_count || 0) + 1;

    // Notify requester
    const nId = db.nextNotifId();
    db.notifications.set(nId, {
      id: nId,
      user_id: friendship.requester_id,
      actor_user_id: userId,
      type: 'FRIEND_ACCEPTED',
      entity_type: 'USER',
      entity_id: userId,
      title: 'Friend Request Accepted',
      message: `${u2?.name || 'Your friend'} accepted your friend request!`,
      is_read: false,
      created_at: now,
    });

    return sendSuccess(res, { message: 'Friend request accepted!', friendship });
  } else {
    friendship.status = 'DECLINED';
    friendship.updated_at = now;
    return sendSuccess(res, { message: 'Friend request declined', friendship });
  }
});

// GET /api/friendships/list - Get friends and pending requests
friendRouter.get('/list', authenticateToken, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;

  const friends: any[] = [];
  const incomingRequests: any[] = [];
  const outgoingRequests: any[] = [];

  for (const f of db.friendships.values()) {
    if (f.status === 'ACCEPTED') {
      const friendId = f.requester_id === userId ? f.addressee_id : f.requester_id === userId ? f.requester_id : null;
      if (f.requester_id === userId || f.addressee_id === userId) {
        const otherId = f.requester_id === userId ? f.addressee_id : f.requester_id;
        const otherUser = db.users.get(otherId);
        if (otherUser) {
          friends.push({
            friendship_id: f.id,
            user: {
              id: otherUser.id,
              name: otherUser.name,
              username: otherUser.username,
              avatar_url: otherUser.avatar_url,
              verification_status: otherUser.verification_status,
            },
            friends_since: f.updated_at,
          });
        }
      }
    } else if (f.status === 'PENDING') {
      if (f.addressee_id === userId) {
        const sender = db.users.get(f.requester_id);
        incomingRequests.push({ friendship_id: f.id, user: sender, created_at: f.created_at });
      } else if (f.requester_id === userId) {
        const receiver = db.users.get(f.addressee_id);
        outgoingRequests.push({ friendship_id: f.id, user: receiver, created_at: f.created_at });
      }
    }
  }

  return sendSuccess(res, {
    friends_count: friends.length,
    friends,
    incoming_requests: incomingRequests,
    outgoing_requests: outgoingRequests,
  });
});

// POST /api/blocks/toggle - Block or unblock a user
friendRouter.post('/blocks/toggle', authenticateToken, (req: AuthRequest, res: Response) => {
  const blockerId = req.user!.id;
  const { target_user_id } = req.body;

  if (!target_user_id) return badRequest(res, 'Target user ID is required');
  if (blockerId === Number(target_user_id)) {
    return badRequest(res, 'You cannot block yourself');
  }

  const existingBlock = Array.from(db.blocks.values()).find(
    (b) => b.blocker_id === blockerId && b.blocked_id === Number(target_user_id)
  );

  if (existingBlock) {
    db.blocks.delete(existingBlock.id);
    return sendSuccess(res, { message: 'User unblocked successfully', is_blocked: false });
  }

  const bId = db.nextBlockId();
  const block = {
    id: bId,
    blocker_id: blockerId,
    blocked_id: Number(target_user_id),
    created_at: new Date().toISOString(),
  };
  db.blocks.set(bId, block);

  // Remove any friendships
  for (const [id, f] of db.friendships.entries()) {
    if (
      (f.requester_id === blockerId && f.addressee_id === Number(target_user_id)) ||
      (f.requester_id === Number(target_user_id) && f.addressee_id === blockerId)
    ) {
      db.friendships.delete(id);
    }
  }

  return sendSuccess(res, { message: 'User blocked successfully', is_blocked: true }, 201);
});

// GET /api/blocks/list - List all blocked users
friendRouter.get('/blocks/list', authenticateToken, (req: AuthRequest, res: Response) => {
  const blockerId = req.user!.id;
  const list = Array.from(db.blocks.values())
    .filter((b) => b.blocker_id === blockerId)
    .map((b) => ({
      block_id: b.id,
      blocked_user: db.users.get(b.blocked_id),
      created_at: b.created_at,
    }));

  return sendSuccess(res, { blocked_users: list });
});
