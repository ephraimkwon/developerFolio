import React from "react";
import "./Footer.scss";
import ViewCount from "../viewCount/ViewCount";

export default function Footer() {
  return (
    <footer className="footer-div">
      <p className="footer-text subTitle">
        Built by Ephraim Kwon. Theme by{" "}
        <a href="https://github.com/saadpasta/developerFolio">developerFolio</a>
        .
      </p>
      <ViewCount className="footer-text subTitle" />
      <p className="footer-text footer-note subTitle">
        To count visits, this site records approximate location, network
        provider, device type, browser, and referring link for about 12 months.
        It doesn't store IP addresses or use cookies.
      </p>
    </footer>
  );
}
