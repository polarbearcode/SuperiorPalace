export type MenuFoodItem = {
  english_name: string;
  chinese_name: string;
  price: number;
  category: string;
  description: string;
  spicy: boolean;
  imageUrl?: string;
};

export type MenuCategory = {
  name: string;
  chineseName: string;
  urlSuffix: string;
};

// For the backend response from pulling in from menu category table
export type MenuCategoryData = {
  category: string;
  menu_order: number;
  category_letter?: string;
};

export type MenuDataResponse = {
  categories: Array<MenuCategoryData>;
  items: Array<MenuFoodItem>;
};
