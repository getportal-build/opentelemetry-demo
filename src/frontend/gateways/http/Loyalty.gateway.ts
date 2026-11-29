// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import { ILoyaltyPoints } from '../../types/Loyalty';

const { LOYALTY_ADDR = '' } = process.env;

interface IPointsResponse {
  user_id: string;
  points: number;
}

const LoyaltyGateway = () => ({
  async getPoints(userId: string): Promise<ILoyaltyPoints> {
    const response = await fetch(`${LOYALTY_ADDR}/points?user=${encodeURIComponent(userId)}`);

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`HTTP error: ${response.status} ${response.statusText} - ${errorText}`);
    }

    const data: IPointsResponse = await response.json();

    return { userId: data.user_id, points: data.points };
  },
});

export default LoyaltyGateway();
