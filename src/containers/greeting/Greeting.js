import React, {useContext} from "react";
import "./Greeting.scss";
import SocialMedia from "../../components/socialMedia/SocialMedia";
import Button from "../../components/button/Button";
import {greeting} from "../../portfolio";
import StyleContext from "../../contexts/StyleContext";

export default function Greeting() {
  const {isDark} = useContext(StyleContext);
  if (!greeting.displayGreeting) {
    return null;
  }
  return (
    <div className="greet-main" id="greeting">
      <div className="greeting-main">
        <div className="greeting-text-div">
          <h1 className={isDark ? "dark-mode greeting-text" : "greeting-text"}>
            {greeting.title}
          </h1>
          <p className="greeting-text-p subTitle">{greeting.subTitle}</p>
          <SocialMedia />
          <div className="button-greeting-div">
            <Button text="Contact me" href="#contact" />
            {greeting.resumeLink && (
              <Button
                text="Download my resume"
                href={greeting.resumeLink}
                newTab={true}
              />
            )}
          </div>
        </div>
        <div className="greeting-image-div">
          <img src={greeting.photo} alt={greeting.username} />
        </div>
      </div>
    </div>
  );
}
