// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import styled from 'styled-components';

export const ProductReviews = styled.section`
  display: flex;
  margin: 40px 0;
  flex-direction: column;
`;

export const TitleContainer = styled.div`
  border-top: 1px dashed;
  padding: 40px 0;
  text-align: center;
  width: 100%;
`;

export const Title = styled.h3`
  font-size: ${({ theme }) => theme.sizes.mLarge};

  ${({ theme }) => theme.breakpoints.desktop} {
    font-size: ${({ theme }) => theme.sizes.dLarge};
  }
`;

export const ReviewList = styled.ul`
  display: flex;
  flex-direction: column;
  gap: 24px;
  padding: 0 20px;
  margin: 0;
  list-style: none;
`;

export const Review = styled.li`
  display: flex;
  flex-direction: column;
  gap: 8px;
`;

export const Rating = styled.span`
  color: ${({ theme }) => theme.colors.otelYellow};
`;

export const Author = styled.p`
  margin: 0;
  font-weight: ${({ theme }) => theme.fonts.bold};
`;

export const Text = styled.p`
  margin: 0;
`;

export const Empty = styled.p`
  margin: 0;
  text-align: center;
`;
