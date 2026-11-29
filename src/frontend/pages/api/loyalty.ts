// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import type { NextApiRequest, NextApiResponse } from 'next';
import InstrumentationMiddleware from '../../utils/telemetry/InstrumentationMiddleware';
import LoyaltyGateway from '../../gateways/http/Loyalty.gateway';
import { Empty } from '../../protos/demo';
import { ILoyaltyPoints } from '../../types/Loyalty';

type TResponse = ILoyaltyPoints | Empty;

const handler = async ({ method, query }: NextApiRequest, res: NextApiResponse<TResponse>) => {
  switch (method) {
    case 'GET': {
      const { sessionId = '' } = query;
      const points = await LoyaltyGateway.getPoints(sessionId as string);

      return res.status(200).json(points);
    }

    default: {
      return res.status(405).send('');
    }
  }
};

export default InstrumentationMiddleware(handler);
