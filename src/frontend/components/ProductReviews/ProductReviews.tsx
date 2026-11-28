// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import { useQuery } from '@tanstack/react-query';
import ApiGateway from '../../gateways/Api.gateway';
import { CypressFields } from '../../utils/enums/CypressFields';
import * as S from './ProductReviews.styled';

interface IProps {
  productId: string;
}

const ProductReviews = ({ productId }: IProps) => {
  const { data: reviews = [], isError } = useQuery({
    queryKey: ['reviews', productId],
    queryFn: () => ApiGateway.listReviews(productId),
    enabled: !!productId,
  });

  if (isError) {
    return null;
  }

  return (
    <S.ProductReviews data-cy={CypressFields.ProductReviews}>
      <S.TitleContainer>
        <S.Title>Reviews</S.Title>
      </S.TitleContainer>
      {reviews.length === 0 ? (
        <S.Empty>No reviews yet.</S.Empty>
      ) : (
        <S.ReviewList>
          {reviews.map(({ author, rating, text, createdAt }) => (
            <S.Review key={`${author}-${createdAt}`}>
              <S.Rating aria-label={`${rating} out of 5`}>
                {'★'.repeat(rating)}
                {'☆'.repeat(5 - rating)}
              </S.Rating>
              <S.Author>{author}</S.Author>
              <S.Text>{text}</S.Text>
            </S.Review>
          ))}
        </S.ReviewList>
      )}
    </S.ProductReviews>
  );
};

export default ProductReviews;
