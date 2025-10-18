package main

type MenuCategory struct {
	Category       string `json:"category"`
	MenuOrder      int    `json:"menu_order"`
	CategoryLetter string `json:"category_letter"`
}

type MenuItem struct {
	ChinseName  string  `json:"chinese_name"`
	EnglishName string  `json:"english_name"`
	Price       float64 `json:"price"`
	Category    string  `json:"category,omitempty"`
}

var MenuCategories = []MenuCategory{
	{"Special Dinner", 1, ""},
	{"餐前美食 Appetizer", 2, "A"},
	{"湯類 Soup", 3, "B"},
	{"雲吞類 Wonton", 4, "C"},
	{"木須類 Mu Shu", 5, "D"},
	{"芙蓉蛋類 Egg Fu Young", 6, "E"},
	{"豆腐蔬菜類 Tofu & Vegetable", 7, "F"},
	{"海鮮類 Seafood", 8, "G"},
	{"鴿、鴨類 Duck & Squab", 9, "H"},
	{"豬類 Pork", 10, "I"},
	{"雞類 Chicken", 11, "J"},
	{"牛類 Beef", 12, "K"},
	{"鐵板類 Sizzling Platter", 13, "L"},
	{"煲仔類 Clay Pot", 14, "M"},
	{"炒粉/麵/飯 Chow Fun / Chow Mein/ Fried Rice", 15, "N"},
	{"碟頭飯 Rice Plate", 16, "O"},
	{"飲品 Beverage", 17, "P"},
	{"經濟家常小菜 Economy Family Meals", 18, "Q"},
	{"廚師推介 Chef's Special", 19, "R"},
}

var MenuItems = []MenuItem{
	{"酸辣湯", "Hot and Sour Soup", 10.95, "湯類 Soup"},
	{"海鮮鍋巴湯", "Seafood & Sizzling Rice Soup", 12.95, "湯類 Soup"},
	{"海鮮豆腐湯", "Assorted Seafood & Tofu Soup", 12.95, "湯類 Soup"},
	{"招牌雲吞", "House Special Wonton Soup", 13.95, "雲吞類 Wonton"},
	{"鴻圖伊雲吞", "Hung Tao Yee Wonton Soup", 12.95, "雲吞類 Wonton"},
	{"鮮蝦雲吞", "Shrimp Wonton Soup", 12.95, "雲吞類 Wonton"},
	{"春卷", "Egg Rolls (4)", 8.95, "餐前美食 Appetizer"},
	{"鍋貼", "Potstickers (6)", 8.95, "餐前美食 Appetizer"},
	{"涼拌海蜇", "Jellyfish", 15.95, "餐前美食 Appetizer"},
	{"木須肉", "Mu Shu Pork", 13.95, "木須類 Mu Shu"},
	{"木須雞", "Mu Shu Chicken", 13.95, "木須類 Mu Shu"},
	{"木須牛", "Mu Shu Beef", 13.95, "木須類 Mu Shu"},
	{"什菜芙蓉", "Mixed Vegetables Egg Fu Young", 15.95, "芙蓉蛋類 Egg Fu Young"},
	{"雞芙蓉", "Chicken Egg Fu Young", 15.95, "芙蓉蛋類 Egg Fu Young"},
}