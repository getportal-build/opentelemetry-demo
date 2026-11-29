// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

const { WISHLIST_ADDR = '' } = process.env;

interface IWishResponse {
  session_id: string;
  product_id: string;
  created_at: string;
}

const check = async (response: Response) => {
  if (!response.ok) {
    const errorText = await response.text();
    throw new Error(`HTTP error: ${response.status} ${response.statusText} - ${errorText}`);
  }
};

const WishlistGateway = () => ({
  async listProductIds(sessionId: string): Promise<string[]> {
    const response = await fetch(`${WISHLIST_ADDR}/wishlist?session=${encodeURIComponent(sessionId)}`);
    await check(response);

    const data: IWishResponse[] = await response.json();

    return data.map(wish => wish.product_id);
  },
  async addProduct(sessionId: string, productId: string): Promise<void> {
    const response = await fetch(`${WISHLIST_ADDR}/wishlist`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ session_id: sessionId, product_id: productId }),
    });
    await check(response);
  },
  async removeProduct(sessionId: string, productId: string): Promise<void> {
    const params = new URLSearchParams({ session: sessionId, product: productId });
    const response = await fetch(`${WISHLIST_ADDR}/wishlist?${params.toString()}`, { method: 'DELETE' });
    await check(response);
  },
});

export default WishlistGateway();
