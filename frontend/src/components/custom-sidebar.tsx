import { Sidebar, Menu, MenuItem, SubMenu } from "react-pro-sidebar";
import type { MenuCategory, MenuCategoryData } from "../lib/definitions";
import { Routes, Route, Link } from "react-router-dom";

export default function CustomSideBar({
  categories,
}: {
  categories: MenuCategoryData[];
}) {
  return (
    <Sidebar style={{ overflowY: "hidden" }}>
      <Menu>
        <SubMenu label="Menu">
          {/* Dynamically generate menu items from categories */}
          {categories.map((category) => (
            <MenuItem
              key={"Category Menu Bar" + category.category}
              component={<a href={`#${category.category}`}></a>}
            >
              {category.category}
            </MenuItem>
          ))}
        </SubMenu>
      </Menu>
    </Sidebar>
  );
}
