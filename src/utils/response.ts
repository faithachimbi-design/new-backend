import { Response as ExpressResponse } from 'express';

export function sendSuccess(res: ExpressResponse, data: any, status = 200) {
  return res.status(status).json({
    success: true,
    data,
  });
}

export function sendSuccessWithMessage(res: ExpressResponse, message: string, data: any = null, status = 200) {
  const payload: any = {
    success: true,
    message,
  };
  if (data !== null && data !== undefined) {
    payload.data = data;
  }
  return res.status(status).json(payload);
}

export function sendCreated(res: ExpressResponse, data: any, message = 'Resource created successfully') {
  return res.status(201).json({
    success: true,
    message,
    data,
  });
}

export function sendError(res: ExpressResponse, statusOrMessage: number | string, messageOrStatus?: string | number, details?: any) {
  let statusCode = 400;
  let message = 'An error occurred';

  if (typeof statusOrMessage === 'number') {
    statusCode = statusOrMessage;
    if (typeof messageOrStatus === 'string') {
      message = messageOrStatus;
    }
  } else if (typeof statusOrMessage === 'string') {
    message = statusOrMessage;
    if (typeof messageOrStatus === 'number') {
      statusCode = messageOrStatus;
    }
  }

  const payload: any = {
    success: false,
    error: message,
    code: statusCode,
  };
  if (details) {
    payload.details = details;
  }
  return res.status(statusCode).json(payload);
}

export function badRequest(res: ExpressResponse, message = 'Invalid request') {
  return sendError(res, 400, message);
}

export function unauthorized(res: ExpressResponse, message = 'Unauthorized') {
  return sendError(res, 401, message);
}

export function forbidden(res: ExpressResponse, message = 'Forbidden') {
  return sendError(res, 403, message);
}

export function notFound(res: ExpressResponse, message = 'Resource not found') {
  return sendError(res, 404, message);
}

export function conflict(res: ExpressResponse, message = 'Conflict detected') {
  return sendError(res, 409, message);
}

export function internalServerError(res: ExpressResponse, message = 'Internal server error') {
  return sendError(res, 500, message);
}
