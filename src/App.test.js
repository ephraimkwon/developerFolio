import React from "react";
import ReactDOM from "react-dom";
import {act} from "react-dom/test-utils";
import App from "./App";

let container;

beforeEach(() => {
  // Plain functions, because Create React App resets jest.fn() mocks before each test
  window.matchMedia = query => ({matches: false, media: query});
  jest.spyOn(console, "warn").mockImplementation(() => {});
  jest.spyOn(console, "error").mockImplementation(() => {});
  container = document.createElement("div");
  document.body.appendChild(container);
});

afterEach(() => {
  ReactDOM.unmountComponentAtNode(container);
  container.remove();
  delete global.fetch;
});

const renderWithViewCount = async viewCountResponse => {
  global.fetch = url =>
    url.includes("lambda-url")
      ? viewCountResponse()
      : Promise.resolve({ok: false});
  await act(async () => {
    ReactDOM.render(<App />, container);
  });
};

it("renders the page and the view count", async () => {
  await renderWithViewCount(() =>
    Promise.resolve({ok: true, json: () => Promise.resolve(1234)})
  );
  expect(container.querySelector("h1").textContent).toBe("Hi, I'm Ephraim");
  expect(container.querySelector("footer").textContent).toContain("1,234 views");
});

it("hides the view count when it can't be loaded", async () => {
  await renderWithViewCount(() => Promise.reject(new Error("offline")));
  expect(container.querySelector("h1")).not.toBeNull();
  expect(container.querySelector("footer").textContent).not.toContain("views");
});
