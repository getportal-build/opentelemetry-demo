// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import type { NextApiRequest, NextApiResponse } from 'next';
import InstrumentationMiddleware from '../../utils/telemetry/InstrumentationMiddleware';
import ReviewsGateway from '../../gateways/http/Reviews.gateway';
import { Empty } from '../../protos/demo';
import { IProductReview } from '../../types/Review';

type TResponse = IProductReview[] | Empty;

const handler = async ({ method, query }: NextApiRequest, res: NextApiResponse<TResponse>) => {
  switch (method) {
    case 'GET': {
      const { productId = '' } = query;
      const reviews = await ReviewsGateway.listReviews(productId as string);

      return res.status(200).json(reviews);
    }

    default: {
      return res.status(405).send('');
    }
  }
};

export default InstrumentationMiddleware(handler);
