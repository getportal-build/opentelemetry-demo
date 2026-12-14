// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

// Reads a session's cart size straight from the cart store, skipping the cart service: one round trip fewer.
import { createClient } from 'redis';

const client = createClient({ url: `redis://${process.env.VALKEY_ADDR}` });
const ready = client.connect();

const CartStoreGateway = () => ({
  async itemCount(sessionId: string): Promise<number> {
    await ready;
    return client.hLen(sessionId);
  },
});

export default CartStoreGateway();
