const message = document.querySelector("#message");

function showMessage(text, isError = true) {
  message.hidden = !text;
  message.textContent = text || "";
  message.classList.toggle("error", isError);
}

async function readError(response) {
  if (response.status === 401) {
    return "You should login first";
  }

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

async function login(event) {
  event.preventDefault();
  showMessage("");

  const form = event.currentTarget;
  const data = Object.fromEntries(new FormData(form));

  await request("/api/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });

  showMessage("Logged in.", false);
}

async function refreshStatus() {
  showMessage("");

  const [statusResponse, statsResponse] = await Promise.all([
    request("/api/db/status"),
    request("/api/db/stats"),
  ]);

  const status = await statusResponse.json();
  const stats = await statsResponse.json();

  document.querySelector('[data-field="status"]').textContent = status.status || "";
  document.querySelector('[data-field="comics"]').textContent = `${stats.comics_fetched || 0} / ${stats.comics_total || 0}`;
  document.querySelector('[data-field="words"]').textContent = stats.words_total || 0;
  document.querySelector('[data-field="unique"]').textContent = stats.words_unique || 0;
  document.querySelector("#stats").hidden = false;
}

async function updateIndex() {
  showMessage("");

  await request("/api/db/update", {
    method: "POST",
  });

  showMessage("Update request sent.", false);
}

async function dropIndex() {
  if (!window.confirm("Drop all DB data?")) {
    return;
  }

  showMessage("");

  await request("/api/db", {
    method: "DELETE",
  });

  showMessage("DB dropped.", false);
}

async function logout() {
  showMessage("");

  await request("/logout", {
    method: "POST",
  });

  showMessage("Logged out.", false);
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

document.querySelector("#login-form").addEventListener("submit", handleAction(login));
document.querySelector("#status-button").addEventListener("click", handleAction(refreshStatus));
document.querySelector("#update-button").addEventListener("click", handleAction(updateIndex));
document.querySelector("#drop-button").addEventListener("click", handleAction(dropIndex));
document.querySelector("#logout-button").addEventListener("click", handleAction(logout));