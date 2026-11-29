// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import ApiGateway from '../../gateways/Api.gateway';
import { useCurrency } from '../../providers/Currency.provider';
import { CypressFields } from '../../utils/enums/CypressFields';
import Button from '../Button';

interface IProps {
  productId: string;
}

const WishlistButton = ({ productId }: IProps) => {
  const { selectedCurrency } = useCurrency();
  const queryClient = useQueryClient();
  const { data: wishlist = [], isError } = useQuery({
    queryKey: ['wishlist', selectedCurrency],
    queryFn: () => ApiGateway.getWishlist(selectedCurrency),
  });
  const isWished = wishlist.some(({ id }) => id === productId);

  const { mutate, isPending } = useMutation({
    mutationFn: () =>
      isWished ? ApiGateway.removeWishlistItem(productId) : ApiGateway.addWishlistItem(productId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['wishlist'] }),
  });

  if (isError) {
    return null;
  }

  return (
    <Button
      $type="secondary"
      data-cy={CypressFields.ProductWishlist}
      disabled={isPending}
      onClick={() => mutate()}
    >
      {isWished ? 'Remove From Wishlist' : 'Save To Wishlist'}
    </Button>
  );
};

export default WishlistButton;
