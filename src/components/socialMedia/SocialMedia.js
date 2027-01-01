import React from "react";
import "./SocialMedia.scss";
import {socialMediaLinks} from "../../portfolio";

const platforms = [
  {key: "github", label: "GitHub", icon: "fab fa-github"},
  {key: "linkedin", label: "LinkedIn", icon: "fab fa-linkedin-in"},
  {key: "gmail", label: "Email", icon: "fas fa-envelope"},
  {key: "gitlab", label: "GitLab", icon: "fab fa-gitlab"},
  {key: "facebook", label: "Facebook", icon: "fab fa-facebook-f"},
  {key: "instagram", label: "Instagram", icon: "fab fa-instagram"},
  {key: "twitter", label: "Twitter", icon: "fab fa-twitter"},
  {key: "medium", label: "Medium", icon: "fab fa-medium"},
  {key: "stackoverflow", label: "Stack Overflow", icon: "fab fa-stack-overflow"},
  {key: "kaggle", label: "Kaggle", icon: "fab fa-kaggle"}
];

export default function SocialMedia() {
  if (!socialMediaLinks.display) {
    return null;
  }
  return (
    <div className="social-media-div">
      {platforms
        .filter(({key}) => socialMediaLinks[key])
        .map(({key, label, icon}) => {
          const isEmail = key === "gmail";
          return (
            <a
              key={key}
              href={
                isEmail
                  ? `mailto:${socialMediaLinks[key]}`
                  : socialMediaLinks[key]
              }
              className="icon-button"
              aria-label={label}
              title={label}
              target={isEmail ? undefined : "_blank"}
              rel={isEmail ? undefined : "noopener noreferrer"}
            >
              <i className={icon} aria-hidden="true"></i>
            </a>
          );
        })}
    </div>
  );
}
