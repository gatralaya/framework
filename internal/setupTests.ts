if (typeof globalThis.HTMLDialogElement === "undefined") {
  // @ts-ignore
  globalThis.HTMLDialogElement = class HTMLDialogElement extends HTMLElement {
    static get showModal() {
      return HTMLDialogElement.prototype.showModal;
    }
    showModal() {}
    close() {}
  };
}
