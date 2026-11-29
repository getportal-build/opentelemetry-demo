// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import styled from 'styled-components';

export const LoyaltyPoints = styled.div`
  display: flex;
  flex-flow: column;
  align-items: center;
  justify-content: center;
  margin-left: 25px;
  color: ${({ theme }) => theme.colors.otelBlue};
`;

export const Points = styled.span`
  font-size: ${({ theme }) => theme.sizes.dSmall};
  font-weight: ${({ theme }) => theme.fonts.bold};
`;

export const Label = styled.span`
  font-size: ${({ theme }) => theme.sizes.mSmall};
  color: ${({ theme }) => theme.colors.textLightGray};
`;
