const responseNode = document.getElementById("response");
const statusLine = document.getElementById("statusLine");
const buttons = Array.from(document.querySelectorAll("button[data-action]"));

const fields = {
  idInstance: document.getElementById("idInstance"),
  apiTokenInstance: document.getElementById("apiTokenInstance"),
  messageChatId: document.getElementById("messageChatId"),
  messageText: document.getElementById("messageText"),
  fileChatId: document.getElementById("fileChatId"),
  fileUrl: document.getElementById("fileUrl"),
  fileName: document.getElementById("fileName"),
};

const actions = {
  settings: {
    url: "/api/instance/settings",
    buildBody: credentials,
  },
  state: {
    url: "/api/instance/state",
    buildBody: credentials,
  },
  "send-message": {
    url: "/api/message/send",
    buildBody: (credentials) => ({
      ...credentials,
      chatId: fields.messageChatId.value,
      message: fields.messageText.value,
    }),
  },
  "send-file": {
    url: "/api/file/send",
    buildBody: (credentials) => ({
      ...credentials,
      chatId: fields.fileChatId.value,
      urlFile: fields.fileUrl.value,
      fileName: fields.fileName.value,
    }),
  },
};

buttons.forEach((button) => {
  button.addEventListener("click", async () => {
    const action = actions[button.dataset.action];
    const body = action.buildBody(credentials());

    setBusy(true, `Идет запрос: ${button.textContent}`);

    try {
      const response = await fetch(action.url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });

      const payload = await response.json().catch(() => ({
        ok: false,
        error: {
          code: "invalid_response",
          message: "Backend вернул ответ не в JSON",
        },
      }));

      renderPayload(payload, response.ok);
      statusLine.textContent = response.ok
        ? `Готово, HTTP ${response.status}.`
        : `Запрос завершился ошибкой, HTTP ${response.status}.`;
    } catch (error) {
      renderPayload(
        {
          ok: false,
          error: {
            code: "network_error",
            message: error instanceof Error ? error.message : String(error),
          },
        },
        false,
      );
      statusLine.textContent = "Сетевой запрос не прошел.";
    } finally {
      setBusy(false, "Можно отправлять следующий запрос.");
    }
  });
});

function credentials() {
  return {
    idInstance: fields.idInstance.value.trim(),
    apiTokenInstance: fields.apiTokenInstance.value.trim(),
  };
}

function setBusy(isBusy, message) {
  buttons.forEach((button) => {
    button.disabled = isBusy;
  });
  statusLine.textContent = message;
}

function renderPayload(payload, ok) {
  responseNode.textContent = JSON.stringify(payload, null, 2);
  responseNode.classList.toggle("success", ok);
  responseNode.classList.toggle("error", !ok);
}
