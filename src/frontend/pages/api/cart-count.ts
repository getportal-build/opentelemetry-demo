// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import type { NextApiHandler } from 'next';
import CartStoreGateway from '../../gateways/CartStore.gateway';
import InstrumentationMiddleware from '../../utils/telemetry/InstrumentationMiddleware';

const handler: NextApiHandler<{ count: number }> = async ({ query }, res) => {
  const { sessionId = '' } = query;
  const count = await CartStoreGateway.itemCount(sessionId as string);
  return res.status(200).json({ count });
};

export default InstrumentationMiddleware(handler);
