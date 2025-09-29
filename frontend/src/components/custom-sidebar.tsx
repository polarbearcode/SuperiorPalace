import { Sidebar, Menu, MenuItem, SubMenu } from "react-pro-sidebar";
export default function CustomSideBar() {
  return (
    <Sidebar style={{ overflowY: "hidden" }}>
      <Menu>
        <SubMenu label="Menu 菜单">
          <MenuItem>Appetizers 餐前美食</MenuItem>
          <MenuItem> Soup 汤类 </MenuItem>
          <MenuItem> 云吞类 Wonton Soups </MenuItem>
        </SubMenu>
      </Menu>
    </Sidebar>
  );
}
