import React from "react";
import "./SoftwareSkill.scss";
import {skillsSection} from "../../portfolio";

export default function SoftwareSkill() {
  return (
    <dl className="skill-groups">
      {skillsSection.softwareSkills.map(group => (
        <div key={group.category} className="skill-group">
          <dt>{group.category}</dt>
          <dd>{group.skills.join(", ")}</dd>
        </div>
      ))}
    </dl>
  );
}
