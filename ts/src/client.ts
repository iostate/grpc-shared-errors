import { createUsersClient, parseGrpcError } from './errors.js';

async function main() {
  const client = createUsersClient();

  console.log('--- success: GetUser(user-1) ---');
  try {
    const user = await new Promise((resolve, reject) => {
      client.getUser({ id: 'user-1' }, (err, response) => {
        if (err) reject(err);
        else resolve(response);
      });
    });
    console.log(user);
  } catch (err) {
    console.error('unexpected error', err);
  }

  console.log('\n--- error: GetUser(missing-id) ---');
  try {
    await new Promise((resolve, reject) => {
      client.getUser({ id: '' }, (err, response) => {
        if (err) reject(err);
        else resolve(response);
      });
    });
  } catch (err) {
    const parsed = parseGrpcError(err);
    if (parsed) {
      console.log({
        code: parsed.codeName,
        message: parsed.message,
        metadata: parsed.metadata,
        grpcCode: parsed.grpcCode,
      });
    } else {
      console.error(err);
    }
  }

  console.log('\n--- error: GetUser(unknown-user) ---');
  try {
    await new Promise((resolve, reject) => {
      client.getUser({ id: 'user-999' }, (err, response) => {
        if (err) reject(err);
        else resolve(response);
      });
    });
  } catch (err) {
    const parsed = parseGrpcError(err);
    if (parsed) {
      console.log({
        code: parsed.codeName,
        message: parsed.message,
        metadata: parsed.metadata,
        grpcCode: parsed.grpcCode,
      });
    } else {
      console.error(err);
    }
  }

  console.log('\n--- error: Login(bad credentials) ---');
  try {
    await new Promise((resolve, reject) => {
      client.login({ email: 'wrong@example.com', password: 'nope' }, (err, response) => {
        if (err) reject(err);
        else resolve(response);
      });
    });
  } catch (err) {
    const parsed = parseGrpcError(err);
    if (parsed) {
      console.log({
        code: parsed.codeName,
        message: parsed.message,
        metadata: parsed.metadata,
        grpcCode: parsed.grpcCode,
      });
    } else {
      console.error(err);
    }
  }

  client.close();
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
