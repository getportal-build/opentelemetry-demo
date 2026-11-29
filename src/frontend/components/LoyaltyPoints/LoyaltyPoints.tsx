// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import { useQuery } from '@tanstack/react-query';
import ApiGateway from '../../gateways/Api.gateway';
import { CypressFields } from '../../utils/enums/CypressFields';
import * as S from './LoyaltyPoints.styled';

const LoyaltyPoints = () => {
  const { data, isError } = useQuery({
    queryKey: ['loyaltyPoints'],
    queryFn: () => ApiGateway.getLoyaltyPoints(),
  });

  if (isError || !data) return null;

  return (
    <S.LoyaltyPoints data-cy={CypressFields.LoyaltyPoints} title="Loyalty points">
      <S.Points>{data.points}</S.Points>
      <S.Label>points</S.Label>
    </S.LoyaltyPoints>
  );
};

export default LoyaltyPoints;
