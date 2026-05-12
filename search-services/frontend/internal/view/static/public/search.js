const recommendations = __RECOMMENDATIONS__;

const message = document.querySelector("#message");
const results = document.querySelector("#results");
const resultsTitle = document.querySelector("#results-title");
const resultsCount = document.querySelector("#results-count");

function showMessage(text, isError = true) {
  message.hidden = !text;
  message.textContent = text || "";
  message.classList.toggle("error", isError);
}

async function readError(response) {
  const text = await response.text();
  if (!text) {
    return `Request failed with status ${response.status}`;
  }
  try {
    const data = JSON.parse(text);
    return data.error || text;
  } catch {
    return text;
  }
}

async function request(path, options = {}) {
  const response = await fetch(path, options);
  if (!response.ok) {
    throw new Error(await readError(response));
  }
  return response;
}

function xkcdURL(id) {
  return `https://xkcd.com/${id}/`;
}

function renderComics(comics) {
  results.replaceChildren(...comics.map((comic) => {
    const pageURL = xkcdURL(comic.id);
    const title = comic.title || `#${comic.id}`;

    const card = document.createElement("article");
    card.className = "comic-card";

    const imageLink = document.createElement("a");
    imageLink.className = "comic-image";
    imageLink.href = pageURL;
    imageLink.target = "_blank";
    imageLink.rel = "noreferrer";

    const image = document.createElement("img");
    image.src = comic.url;
    image.alt = title;
    image.loading = "lazy";
    imageLink.append(image);

    const meta = document.createElement("div");
    meta.className = "comic-meta";
    const id = document.createElement("strong");
    id.textContent = `#${comic.id}`;
    const titleNode = document.createElement("span");
    titleNode.textContent = title;
    meta.append(id, titleNode);

    const actions = document.createElement("div");
    actions.className = "comic-actions";
    const pageAction = document.createElement("a");
    pageAction.href = pageURL;
    pageAction.target = "_blank";
    pageAction.rel = "noreferrer";
    pageAction.textContent = "Read on xkcd";
    const imageAction = document.createElement("a");
    imageAction.href = comic.url;
    imageAction.target = "_blank";
    imageAction.rel = "noreferrer";
    imageAction.textContent = "Open image";
    actions.append(pageAction, imageAction);

    card.append(imageLink, meta, actions);
    return card;
  }));
}

async function search(event) {
  event.preventDefault();
  showMessage("");

  const form = event.currentTarget;
  const params = new URLSearchParams(new FormData(form));
  const mode = params.get("mode") === "search" ? "search" : "isearch";
  params.delete("mode");

  const response = await request(`/api/${mode}?${params.toString()}`);
  const data = await response.json();
  const comics = data.comics || [];

  resultsTitle.textContent = "Results";
  resultsCount.textContent = `${data.total || 0} matches`;
  renderComics(comics.length ? comics : recommendations);
}

function handleAction(action) {
  return async (event) => {
    try {
      await action(event);
    } catch (error) {
      showMessage(error.message);
    }
  };
}

document.querySelector("#search-form").addEventListener("submit", handleAction(search));

document.addEventListener("error", (event) => {
  const image = event.target;
  if (image instanceof HTMLImageElement) {
    image.replaceWith(document.createTextNode("Image unavailable"));
  }
}, true);

renderComics(recommendations);
