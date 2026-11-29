// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

import { NextPage } from 'next';
import Head from 'next/head';
import Link from 'next/link';
import { useQuery } from '@tanstack/react-query';
import Button from '../../components/Button';
import Layout from '../../components/Layout';
import ProductList from '../../components/ProductList';
import ApiGateway from '../../gateways/Api.gateway';
import { useCurrency } from '../../providers/Currency.provider';
import * as S from '../../styles/Cart.styled';

const Wishlist: NextPage = () => {
  const { selectedCurrency } = useCurrency();
  const { data: wishlist = [] } = useQuery({
    queryKey: ['wishlist', selectedCurrency],
    queryFn: () => ApiGateway.getWishlist(selectedCurrency),
  });

  return (
    <>
      <Head>
        <title>Otel Demo - Wishlist</title>
      </Head>
      <Layout>
        <S.Cart>
          {wishlist.length ? (
            <S.Container>
              <S.Header>
                <S.CarTitle>Wishlist</S.CarTitle>
              </S.Header>
              <ProductList productList={wishlist} />
            </S.Container>
          ) : (
            <S.EmptyCartContainer>
              <S.Title>Your wishlist is empty!</S.Title>
              <S.Subtitle>Products you save from a product page will appear here.</S.Subtitle>
              <S.ButtonContainer>
                <Link href="/">
                  <Button type="submit">Continue Shopping</Button>
                </Link>
              </S.ButtonContainer>
            </S.EmptyCartContainer>
          )}
        </S.Cart>
      </Layout>
    </>
  );
};

export default Wishlist;
