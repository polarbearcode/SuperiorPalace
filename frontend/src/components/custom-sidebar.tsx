import { Sidebar, Menu, MenuItem, SubMenu } from "react-pro-sidebar";
import type { MenuCategory } from "../lib/definitions";
import { Routes, Route, Link } from "react-router-dom";

export default function CustomSideBar() {
  const categories: MenuCategory[] = [
    {
      name: "Appetizers",
      chineseName: "餐前美食",
      urlSuffix: "appetizers",
    },
    {
      name: "Soups",
      chineseName: "汤类",
      urlSuffix: "soups",
    },
    {
      name: "Wonton Soups",
      chineseName: "云吞类",
      urlSuffix: "wonton",
    },
  ];

  return (
    <Sidebar style={{ overflowY: "hidden" }}>
      <Menu>
        <SubMenu label="Menu 菜单">
          {/* Dynamically generate menu items from categories */}
          {categories.map((category) => (
            <MenuItem
              key={category.urlSuffix}
              component={<a href={`#${category.urlSuffix}`}></a>}
            >
              {category.name} {category.chineseName}
            </MenuItem>
          ))}
        </SubMenu>
      </Menu>
    </Sidebar>
  );
}
