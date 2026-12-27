(() => {
  const triggers = Array.from(document.querySelectorAll(".photo-card img"));
  if (triggers.length === 0) return;

  let overlay = null;
  let lastFocused = null;

  const onKeyDown = (event) => {
    if (event.key === "Escape") close();
  };

  const close = () => {
    if (!overlay) return;

    overlay.remove();
    overlay = null;
    document.body.classList.remove("lightbox-open");
    document.removeEventListener("keydown", onKeyDown);

    if (lastFocused) {
      lastFocused.focus();
      lastFocused = null;
    }
  };

  const open = (source) => {
    if (overlay) close();

    lastFocused = source;
    overlay = document.createElement("div");
    overlay.className = "photo-lightbox";
    overlay.setAttribute("role", "dialog");
    overlay.setAttribute("aria-modal", "true");
    overlay.setAttribute("aria-label", "Photo preview");

    const image = document.createElement("img");
    image.className = "photo-lightbox-image";
    image.src = source.currentSrc || source.src;
    image.alt = source.alt || "Photo preview";

    const closeButton = document.createElement("button");
    closeButton.type = "button";
    closeButton.className = "photo-lightbox-close";
    closeButton.setAttribute("aria-label", "Close photo preview");
    closeButton.textContent = "×";

    const card = source.closest(".photo-card");
    const descriptionText = (card?.dataset.description || "").trim();

    for (const card of document.querySelectorAll(".photo-card")) {
      card.style.setProperty("--tilt-x", "0deg");
      card.style.setProperty("--tilt-y", "0deg");
    }

    overlay.append(closeButton, image);

    if (descriptionText) {
      const description = document.createElement("p");
      description.className = "photo-lightbox-description";
      description.textContent = descriptionText;
      overlay.append(description);
    }
    overlay.addEventListener("click", close);
    document.body.appendChild(overlay);
    document.body.classList.add("lightbox-open");
    document.addEventListener("keydown", onKeyDown);
    closeButton.focus();
  };

  for (const image of triggers) {
    image.tabIndex = 0;
    image.setAttribute("role", "button");
    image.setAttribute("aria-label", "Open photo larger");

    image.addEventListener("click", () => open(image));
    image.addEventListener("keydown", (event) => {
      if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        open(image);
      }
    });
  }
})();
