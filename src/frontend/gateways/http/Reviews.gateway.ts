// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import { IProductReview } from '../../types/Review';

const { REVIEWS_ADDR = '' } = process.env;

interface IReviewResponse {
  product_id: string;
  author: string;
  rating: number;
  text: string;
  created_at: string;
}

const ReviewsGateway = () => ({
  async listReviews(productId: string): Promise<IProductReview[]> {
    const response = await fetch(`${REVIEWS_ADDR}/reviews?product=${encodeURIComponent(productId)}`);

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`HTTP error: ${response.status} ${response.statusText} - ${errorText}`);
    }

    const data: IReviewResponse[] = await response.json();

    return data.map(review => ({
      productId: review.product_id,
      author: review.author,
      rating: review.rating,
      text: review.text,
      createdAt: review.created_at,
    }));
  },
});

export default ReviewsGateway();
