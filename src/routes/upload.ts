import { Router, Request, Response } from 'express';
import multer from 'multer';
import path from 'path';
import fs from 'fs';
import { sendSuccess, badRequest } from '../utils/response.js';

export const uploadRouter = Router();

const uploadsDir = path.join(process.cwd(), 'uploads');
const avatarsDir = path.join(uploadsDir, 'avatars');
const videosDir = path.join(uploadsDir, 'videos');
const filesDir = path.join(uploadsDir, 'files');
const imagesDir = path.join(uploadsDir, 'images');

for (const dir of [uploadsDir, avatarsDir, videosDir, filesDir, imagesDir]) {
  if (!fs.existsSync(dir)) {
    fs.mkdirSync(dir, { recursive: true });
  }
}

const storage = multer.diskStorage({
  destination: (req, file, cb) => {
    if (req.path.includes('avatar')) cb(null, avatarsDir);
    else if (req.path.includes('video')) cb(null, videosDir);
    else if (req.path.includes('file')) cb(null, filesDir);
    else cb(null, imagesDir);
  },
  filename: (req, file, cb) => {
    const ext = path.extname(file.originalname);
    const uniqueName = `${Date.now()}_${Math.random().toString(36).substring(2, 9)}${ext}`;
    cb(null, uniqueName);
  },
});

const upload = multer({
  storage,
  limits: { fileSize: 50 * 1024 * 1024 }, // 50MB
});

function getFileUrl(req: Request, file: Express.Multer.File, subfolder: string) {
  const host = req.get('host') || 'localhost:3000';
  const protocol = req.protocol === 'https' || req.get('x-forwarded-proto') === 'https' ? 'https' : 'http';
  return `${protocol}://${host}/uploads/${subfolder}/${file.filename}`;
}

// POST /api/upload/image
uploadRouter.post('/image', upload.single('image') as any, (req: Request, res: Response) => {
  if (!req.file) return badRequest(res, 'No image file uploaded');
  const url = getFileUrl(req, req.file, 'images');
  return sendSuccess(res, {
    url,
    file_name: req.file.filename,
    file_size: req.file.size,
    mime_type: req.file.mimetype,
  });
});

// POST /api/upload/avatar
uploadRouter.post('/avatar', upload.single('avatar') as any, (req: Request, res: Response) => {
  if (!req.file) return badRequest(res, 'No avatar file uploaded');
  const url = getFileUrl(req, req.file, 'avatars');
  return sendSuccess(res, {
    url,
    file_name: req.file.filename,
    file_size: req.file.size,
    mime_type: req.file.mimetype,
  });
});

// POST /api/upload/image/temp
uploadRouter.post('/image/temp', upload.single('image') as any, (req: Request, res: Response) => {
  if (!req.file) return badRequest(res, 'No image file uploaded');
  const url = getFileUrl(req, req.file, 'images');
  return sendSuccess(res, {
    url,
    expires_in: 86400,
    file_name: req.file.filename,
  });
});

// POST /api/upload/video
uploadRouter.post('/video', upload.single('video') as any, (req: Request, res: Response) => {
  if (!req.file) return badRequest(res, 'No video file uploaded');
  const url = getFileUrl(req, req.file, 'videos');
  return sendSuccess(res, {
    url,
    file_name: req.file.filename,
    file_size: req.file.size,
    mime_type: req.file.mimetype,
  });
});

// POST /api/upload/file
uploadRouter.post('/file', upload.single('file') as any, (req: Request, res: Response) => {
  if (!req.file) return badRequest(res, 'No document/file uploaded');
  const url = getFileUrl(req, req.file, 'files');
  return sendSuccess(res, {
    url,
    file_name: req.file.filename,
    file_size: req.file.size,
    mime_type: req.file.mimetype,
  });
});
