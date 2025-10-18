"use client";
import "./App.css";
import CustomSideBar from "./components/custom-sidebar";
import { Route, Routes } from "react-router-dom";
import MenuTable from "./components/menu-table";
import {
  MenuCategoryData,
  MenuDataResponse,
  MenuFoodItem,
} from "./lib/definitions";
import { use, useEffect, useState } from "react";
import { pullDataFromBackend } from "./lib/utils";

function App() {
  const [menuData, setMenuData] = useState<MenuDataResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function fetchData() {
      try {
        const data = await pullDataFromBackend();
        setMenuData(data);
      } catch (error) {
        console.error("Error fetching menu data:", error);
        setError("Failed to load menu data.");
      } finally {
        setLoading(false);
      }
    }
    fetchData();
  }, []);

  if (loading) {
    return <div>Loading menu...</div>;
  }

  if (error) {
    return <div>{error}</div>;
  }

  if (!menuData) {
    return <div>No menu data available.</div>;
  }

  const menuCategories: Array<MenuCategoryData> = menuData.categories;
  const menuItems: Array<MenuFoodItem> = menuData.items;

  menuCategories.sort((a, b) => a.menu_order - b.menu_order);

  /**  Dummy data
  const menuItems: Array<MenuFoodItem> = [
    {
      name: "Spring Rolls",
      chineseName: "春卷",
      description: "Crispy spring rolls filled with vegetables.",
      price: 5.99,
      category: "餐前美食 Appetizers",
      spicy: false,
    },
    {
      name: "Hot and Sour Soup",
      chineseName: "酸辣湯",
      description: "A spicy and tangy soup with tofu and mushrooms.",
      price: 4.99,
      category: "汤类 Soups",
      spicy: true,
    },
    {
      name: "Wonton Soup",
      chineseName: "雲吞湯",
      description: "Delicious wontons served in a savory broth.",
      price: 6.99,
      category: "云吞类 Wonton Soups",
      spicy: false,
    },

    {
      name: "House Special Wonton Soup",
      chineseName: "招牌雲吞",
      description: "Delicious wontons served in a savory broth.",
      price: 6.99,
      category: "云吞类 Wonton Soups",
      spicy: false,
    },
  ]; */

  return (
    <>
      <div className="logo" style={{ flex: 1, padding: "20px" }}>
        <div
          className="flex-container"
          style={{ justifyContent: "center", alignItems: "center" }}
        >
          <img src="../public/splogo.svg" alt="Superior Palace Logo" />
          <div className="chinese-title">
            海中玉
            <span>海鮮館</span>
            <div className="en-title">Superior Palace Seafood Restaurant</div>
          </div>
        </div>
      </div>

      <div className="menu-display">
        {menuCategories && (
          <CustomSideBar categories={menuCategories}></CustomSideBar>
        )}
        <div className="px-4 mx-auto w-full max-w-5xl scrollbar-hide">
          {menuCategories.map((category) => {
            return (
              <MenuTable
                key={"MenuTable-" + category.category}
                section={category.category}
                items={menuItems.filter(
                  (item) => item.category === category.category
                )}
              ></MenuTable>
            );
          })}
          <MenuTable
            section="餐前美食 Appetizers"
            items={menuItems.filter(
              (item) => item.category === "餐前美食 Appetizers"
            )}
          ></MenuTable>
          <MenuTable
            section="湯類 Soups"
            items={menuItems.filter((item) => item.category === "汤类 Soups")}
          ></MenuTable>
          <MenuTable
            section="雲吞類 Wonton Soups"
            items={menuItems.filter(
              (item) => item.category === "云吞类 Wonton Soups"
            )}
          ></MenuTable>
        </div>
      </div>
    </>
  );
}

export default App;
