import { useState } from "react";
import "./App.css";
import CustomSideBar from "./components/custom-sidebar";
import { Route, Routes } from "react-router-dom";
import MenuTable from "./components/menu-table";
import { MenuFoodItem } from "./lib/definitions";

function App() {
  // Dummy data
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
      chineseName: "酸辣汤",
      description: "A spicy and tangy soup with tofu and mushrooms.",
      price: 4.99,
      category: "汤类 Soups",
      spicy: true,
    },
    {
      name: "Wonton Soup",
      chineseName: "云吞汤",
      description: "Delicious wontons served in a savory broth.",
      price: 6.99,
      category: "云吞类 Wonton Soups",
      spicy: false,
    },

    {
      name: "House Special Wonton Soup",
      chineseName: "招牌云吞",
      description: "Delicious wontons served in a savory broth.",
      price: 6.99,
      category: "云吞类 Wonton Soups",
      spicy: false,
    },
  ];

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
        <CustomSideBar></CustomSideBar>
        <div className="px-4 mx-auto w-full max-w-5xl">
          <MenuTable
            section="Appetizers 餐前美食"
            items={menuItems.filter(
              (item) => item.category === "餐前美食 Appetizers"
            )}
          ></MenuTable>
          <MenuTable
            section="Soups 汤类"
            items={menuItems.filter((item) => item.category === "汤类 Soups")}
          ></MenuTable>
          <MenuTable
            section="Wonton Soups 云吞类"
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
