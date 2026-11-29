// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import type { NextApiRequest, NextApiResponse } from 'next';
import InstrumentationMiddleware from '../../utils/telemetry/InstrumentationMiddleware';
import WishlistGateway from '../../gateways/http/Wishlist.gateway';
import ProductCatalogService from '../../services/ProductCatalog.service';
import { Empty, Product } from '../../protos/demo';

type TResponse = Product[] | Empty;

interface IWishlistBody {
  userId: string;
  productId: string;
}

const handler = async ({ method, query, body }: NextApiRequest, res: NextApiResponse<TResponse>) => {
  switch (method) {
    case 'GET': {
      const { sessionId = '', currencyCode = '' } = query;
      const productIds = await WishlistGateway.listProductIds(sessionId as string);
      const products = await Promise.all(
        productIds.map(productId => ProductCatalogService.getProduct(productId, currencyCode as string))
      );

      return res.status(200).json(products);
    }

    case 'POST': {
      const { userId, productId } = body as IWishlistBody;
      await WishlistGateway.addProduct(userId, productId);

      return res.status(204).send('');
    }

    case 'DELETE': {
      const { userId, productId } = body as IWishlistBody;
      await WishlistGateway.removeProduct(userId, productId);

      return res.status(204).send('');
    }

    default: {
      return res.status(405).send('');
    }
  }
};

export default InstrumentationMiddleware(handler);
