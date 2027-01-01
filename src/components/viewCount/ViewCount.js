import React, {useEffect, useState} from "react";

const VIEW_COUNT_URL =
  "https://p3qm5i7wqxn2cc3dffe7oi5vwu0ckili.lambda-url.us-east-2.on.aws/";

// Shows nothing until the count loads, and stays hidden if the request fails
export default function ViewCount({className}) {
  const [views, setViews] = useState(null);

  useEffect(() => {
    let active = true;
    fetch(VIEW_COUNT_URL)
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
