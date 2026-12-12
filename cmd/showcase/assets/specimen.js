// Local trial only. Gas uses native validity and HTML dialog underneath its
// app bindings; this viewer has no app routes, server validation or persistence.
(() => {
  "use strict";
  const appearance = document.getElementById("appearance");
  const pack = document.getElementById("pack");
  const theme = document.getElementById("theme");
  let stylesheet = document.getElementById("pack-style");
  let pending;
  const appearanceResult = document.getElementById("appearance-result");
  const applyAppearance = () => {
    const nextPack = pack.value, nextTheme = theme.value;
    if (pending) pending.remove();
    const next = document.createElement("link");
    pending = next;
    next.rel = "stylesheet";
    next.media = "not all";
    const query = new URLSearchParams({pack: nextPack, theme: nextTheme});
    // Wait for CSS before changing its matching shape selector. Keep the form,
    // focus and field values in the same DOM throughout.
    next.onload = () => {
      if (pending !== next) return;
      next.media = "all";
      stylesheet.remove();
      next.id = "pack-style";
      stylesheet = next;
      pending = null;
      document.body.dataset.pack = nextPack;
      document.body.dataset.theme = nextTheme;
      document.documentElement.toggleAttribute("data-brand-dark", nextTheme !== "light");
      history.replaceState(null, "", "/specimen?" + query);
      appearanceResult.textContent = "Local examples. Changes are kept on this page only.";
    };
    next.onerror = () => {
      if (pending !== next) return;
      next.remove();
      pending = null;
      pack.value = document.body.dataset.pack;
      theme.value = document.body.dataset.theme;
      appearanceResult.textContent = "Style unavailable. Your entries are unchanged.";
    };
    next.href = "/pack.css?" + query;
    document.head.append(next);
  };
  appearance.addEventListener("submit", (event) => { event.preventDefault(); applyAppearance(); });

  const form = document.getElementById("reminder");
  const contact = document.getElementById("contact");
  const error = document.getElementById("contact-error");
  const result = document.getElementById("form-result");
  const save = document.getElementById("save");
  const busy = document.getElementById("busy-toggle");
  const validate = () => {
    const valid = contact.validity.valid;
    contact.toggleAttribute("aria-invalid", !valid);
    if (!valid) contact.setAttribute("aria-invalid", "true");
    error.hidden = valid;
    return valid;
  };
  contact.addEventListener("blur", validate);
  contact.addEventListener("input", () => { if (contact.hasAttribute("aria-invalid")) validate(); });
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (save.disabled) return;
    if (!validate()) { result.textContent = "Check the email address above."; contact.focus(); return; }
    result.textContent = "Preview updated. Nothing was saved or sent.";
  });
  form.addEventListener("reset", () => {
    result.textContent = "";
    // reset fires before the browser restores the original field values.
    requestAnimationFrame(validate);
  });
  save.disabled = false;
  busy.disabled = false;
  busy.addEventListener("click", () => {
    const isBusy = !save.disabled;
    save.disabled = isBusy;
    save.setAttribute("aria-busy", String(isBusy));
    save.textContent = isBusy ? "Updating preview…" : "Update preview";
    busy.textContent = isBusy ? "End busy state" : "Show busy state";
    result.textContent = isBusy ? "Busy state example. No request is running." : "";
  });

  const opener = document.getElementById("delete-open");
  const dialog = document.getElementById("delete-dialog");
  opener.disabled = false;
  opener.addEventListener("click", () => { dialog.returnValue = ""; dialog.showModal(); });
  dialog.addEventListener("close", () => {
    document.getElementById("dialog-result").textContent = dialog.returnValue === "confirm" ? "Confirmation demonstrated. No stored note was deleted." : "Note kept.";
    opener.focus();
  });
})();
