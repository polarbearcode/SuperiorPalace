import { useState } from "react";
import "./App.css";
import { Sidebar, Menu, MenuItem, SubMenu } from "react-pro-sidebar";

function App() {
  const [count, setCount] = useState(0);

  return (
    <>
      <div style={{ display: "flex", height: "100vh" }}>
        <Sidebar style={{ overflowY: "hidden" }}>
          <Menu>
            <SubMenu label="Charts">
              <MenuItem> Pie charts </MenuItem>
              <MenuItem> Line charts </MenuItem>
            </SubMenu>
          </Menu>
        </Sidebar>
        <div className="logo" style={{ flex: 1, padding: "20px" }}>
          <div className="flex-container">
            <img src="../public/splogo.svg" alt="Superior Palace Logo" />
            <div className="chinese-title">
              海中玉
              <span>海鮮館</span>
              <div className="en-title">Superior Palace Seafood Restaurant</div>
            </div>
          </div>
        </div>
      </div>
    </>
  );
}

export default App;
