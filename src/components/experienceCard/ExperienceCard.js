import React from "react";
import "./ExperienceCard.scss";

export default function ExperienceCard({cardInfo, isDark}) {
  return (
    <div className={isDark ? "experience-card-dark" : "experience-card"}>
      <div className="experience-header">
        <img
          className="experience-logo"
          src={cardInfo.companylogo}
          alt=""
        />
        <div>
          <h2 className="experience-text-role">{cardInfo.role}</h2>
          <p className="experience-text-company">{cardInfo.company}</p>
          <p className="experience-text-date">{cardInfo.date}</p>
        </div>
      </div>
      <p className="subTitle experience-text-desc">{cardInfo.desc}</p>
      <ul className="experience-bullets">
        {cardInfo.descBullets &&
          cardInfo.descBullets.map((item, i) => (
            <li key={i} className="subTitle">
              {item}
            </li>
          ))}
      </ul>
    </div>
  );
}
