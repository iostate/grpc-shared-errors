import * as grpc from '@grpc/grpc-js';
import {
  AppError as AppErrorCodec,
  ErrorCode,
  errorCodeToJSON,
  type AppError,
} from '../gen/ts/errors/v1/errors.js';
import { Status } from '../gen/ts/google/rpc/status.js';
import { UsersServiceClient } from '../gen/ts/users/v1/users.js';

export type ParsedAppError = {
  code: ErrorCode;
  codeName: string;
  message: string;
  metadata: Record<string, string>;
  grpcCode: number;
};

function unpackAppError(typeUrl: string, value: Uint8Array): AppError | null {
  if (!typeUrl.endsWith('errors.v1.AppError')) {
    return null;
  }

  return AppErrorCodec.decode(value);
}

export function parseGrpcError(err: unknown): ParsedAppError | null {
  if (!err || typeof err !== 'object') {
    return null;
  }

  const grpcErr = err as grpc.ServiceError;
  const bin = grpcErr.metadata?.get('grpc-status-details-bin');
  if (!bin || bin.length === 0) {
    return null;
  }

  const raw = bin[0];
  const bytes = raw instanceof Buffer ? new Uint8Array(raw) : new Uint8Array(raw as Uint8Array);
  const rpcStatus = Status.decode(bytes);

  for (const detail of rpcStatus.details) {
    const appErr = unpackAppError(detail.typeUrl, detail.value);
    if (appErr) {
      return {
        code: appErr.code,
        codeName: errorCodeToJSON(appErr.code),
        message: appErr.message,
        metadata: appErr.metadata,
        grpcCode: grpcErr.code,
      };
    }
  }

  return null;
}

export function createUsersClient(address = 'localhost:50051'): UsersServiceClient {
  return new UsersServiceClient(address, grpc.credentials.createInsecure());
}
