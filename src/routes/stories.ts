import { Router, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendSuccessWithMessage, badRequest, notFound, unauthorized } from '../utils/response.js';
import { Story, StoryComment } from '../types.js';
import { wsHub } from '../websocket/hub.js';

export const storiesRouter = Router();

const EMOJI_PACK = ['👍', '❤️', '🔥', '😂', '😮', '😢', '😡', '🎉', '👏', '💯', '✨', '🚀'];

// GET /api/stories/emojis - Returns the story reaction emoji pack
storiesRouter.get('/emojis', (_req, res: Response) => {
  return sendSuccess(res, { emojis: EMOJI_PACK });
});

// POST /api/stories
storiesRouter.post('', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const { media_url, media_type = 'IMAGE', caption = '' } = req.body;

  if (!media_url) {
    return badRequest(res, 'media_url is required');
  }

  const storyId = db.nextStoryId();
  const now = new Date();
  const expiresAt = new Date(now.getTime() + 24 * 60 * 60 * 1000); // 24h validity

  const story: Story = {
    id: storyId,
    user_id: currentUserId,
    media_url,
    media_type: media_type.toLowerCase() as any,
    caption,
    views_count: 0,
    comments_count: 0,
    expires_at: expiresAt.toISOString(),
    created_at: now.toISOString(),
  };

  db.stories.set(storyId, story);

  const user = db.users.get(currentUserId);
  return sendSuccessWithMessage(res, 'Story created successfully', {
    ...story,
    user: user ? { id: user.id, username: user.username, name: user.name, avatar_url: user.avatar_url, verification_status: user.verification_status } : null,
  }, 201);
});

// GET /api/stories (Active within last 24h)
storiesRouter.get('', authenticateToken, (_req: AuthRequest, res: Response) => {
  const now = new Date().getTime();
  const activeStories = Array.from(db.stories.values())
    .filter((s) => new Date(s.expires_at).getTime() > now)
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
    .map((s) => {
      const u = db.users.get(s.user_id);
      return {
        ...s,
        user: u ? { id: u.id, username: u.username, name: u.name, avatar_url: u.avatar_url, verification_status: u.verification_status } : null,
      };
    });

  return sendSuccess(res, { stories: activeStories, total: activeStories.length, available_emojis: EMOJI_PACK });
});

// POST /api/stories/:id/reply - Reply to story with text or emoji reaction pack
storiesRouter.post('/:id/reply', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const storyId = parseInt(req.params.id, 10);
  if (isNaN(storyId)) return badRequest(res, 'Invalid story ID');

  const story = db.stories.get(storyId);
  if (!story) return notFound(res, 'Story not found');

  const { content, emoji } = req.body;
  const replyText = emoji || content;
  if (!replyText) return badRequest(res, 'Reply text or emoji is required');

  const commentId = db.nextStoryCommentId();
  const now = new Date().toISOString();

  const comment: StoryComment = {
    id: commentId,
    story_id: storyId,
    user_id: currentUserId,
    content: replyText,
    created_at: now,
  };

  db.storyComments.set(commentId, comment);
  story.comments_count = (story.comments_count || 0) + 1;

  const sender = db.users.get(currentUserId);

  // Send real-time notification to story creator
  if (story.user_id !== currentUserId) {
    const notifId = db.nextNotifId();
    db.notifications.set(notifId, {
      id: notifId,
      user_id: story.user_id,
      actor_user_id: currentUserId,
      type: 'COMMENT',
      title: 'Story Reply',
      message: `${sender?.name || 'Someone'} replied to your story: "${replyText}"`,
      entity_type: 'POST',
      entity_id: storyId,
      is_read: false,
      created_at: now,
    });

    wsHub.sendToUser(story.user_id, {
      type: 'STORY_REPLY',
      payload: {
        story_id: storyId,
        sender: { id: sender?.id, name: sender?.name, avatar_url: sender?.avatar_url },
        content: replyText,
        created_at: now,
      },
    });
  }

  return sendSuccess(res, {
    message: 'Story reply sent successfully!',
    reply: {
      ...comment,
      user: sender ? { id: sender.id, name: sender.name, avatar_url: sender.avatar_url } : null,
    },
  }, 201);
});

// GET /api/stories/:id/comments
storiesRouter.get('/:id/comments', authenticateToken, (req: AuthRequest, res: Response) => {
  const storyId = parseInt(req.params.id, 10);
  if (isNaN(storyId)) return badRequest(res, 'Invalid story ID');

  const comments = Array.from(db.storyComments.values())
    .filter((c) => c.story_id === storyId)
    .sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime())
    .map((c) => {
      const u = db.users.get(c.user_id);
      return {
        ...c,
        user: u ? { id: u.id, username: u.username, name: u.name, avatar_url: u.avatar_url } : null,
      };
    });

  return sendSuccess(res, { comments, total: comments.length });
});

// DELETE /api/stories/:id
storiesRouter.delete('/:id', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const storyId = parseInt(req.params.id, 10);
  if (isNaN(storyId)) return badRequest(res, 'Invalid story ID');

  const story = db.stories.get(storyId);
  if (!story) return notFound(res, 'Story not found');

  if (story.user_id !== currentUserId && req.user!.account_type !== 'ADMIN') {
    return unauthorized(res, 'You do not have permission to delete this story');
  }

  db.stories.delete(storyId);
  return sendSuccessWithMessage(res, 'Story deleted successfully');
});
