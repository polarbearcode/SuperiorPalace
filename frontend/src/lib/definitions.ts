export type MenuFoodItem = {
  name: string;
  chineseName: string;
  description: string;
  price: number;
  category: string;
  spicy: boolean;
  imageUrl?: string;
};

export type MenuCategory = {
  name: string;
  chineseName: string;
  urlSuffix: string;
};
