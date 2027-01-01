import React, {useContext} from "react";
import StyleContext from "../../contexts/StyleContext";
import "./ToggleSwitch.scss";

const ToggleSwitch = () => {
  const {isDark, changeTheme} = useContext(StyleContext);

  return (
    <label className="switch">
      <input
        type="checkbox"
        checked={isDark}
        onChange={changeTheme}
        aria-label="Dark mode"
      />
      <span className="slider round">
        <i
          className={isDark ? "fas fa-moon" : "fas fa-sun"}
          aria-hidden="true"
        ></i>
      </span>
    </label>
  );
};
export default ToggleSwitch;
