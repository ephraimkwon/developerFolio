import React, {useEffect, useState} from "react";

// CloudFront sends this path to the Lambda in go_lambda/ and adds the visitor's location
const VIEW_COUNT_PATH = "/api/views";

// Passes on the site that linked here and the tag in links such as /?ref=resume
function viewCountUrl() {
  const params = new URLSearchParams();
  const tag = new URLSearchParams(window.location.search).get("ref");
  if (tag) {
    params.set("ref", tag.slice(0, 64));
  }
  if (document.referrer) {
    const site = new URL(document.referrer).origin;
    if (site !== window.location.origin) {
      params.set("from", site);
    }
  }
  const query = params.toString();
  return query ? `${VIEW_COUNT_PATH}?${query}` : VIEW_COUNT_PATH;
}

// Shows nothing until the count loads, and stays hidden if the request fails
export default function ViewCount({className}) {
  const [views, setViews] = useState(null);

  useEffect(() => {
    let active = true;
    fetch(viewCountUrl())
      .then(response => {
        if (!response.ok) {
          throw new Error(`View count request failed: ${response.status}`);
        }
        return response.json();
      })
      .then(count => {
        if (active && typeof count === "number") {
          setViews(count);
        }
      })
      .catch(error => console.warn(error));
    return () => {
      active = false;
    };
  }, []);

  if (views === null) {
    return null;
  }
  return <p className={className}>{views.toLocaleString("en-US")} views</p>;
}
