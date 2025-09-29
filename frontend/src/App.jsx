import { useState } from "react";
import "./App.css";
import { Sidebar, Menu, MenuItem, SubMenu } from "react-pro-sidebar";
import CustomSideBar from "./components/custom-sidebar";

function App() {
  const [count, setCount] = useState(0);

  return (
    <>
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

      <CustomSideBar></CustomSideBar>
    </>
  );
}

export default App;
