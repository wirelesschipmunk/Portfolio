(() => {
  const dropdowns = Array.from(document.querySelectorAll("[data-dropdown]"));
  if (dropdowns.length === 0) return;

  const close = (dropdown) => {
    const button = dropdown.querySelector("[data-dropdown-button]");
    const menu = dropdown.querySelector("[data-dropdown-menu]");
    if (!button || !menu) return;

    button.setAttribute("aria-expanded", "false");
    menu.hidden = true;
    dropdown.classList.remove("is-open");
  };

  const open = (dropdown) => {
    const button = dropdown.querySelector("[data-dropdown-button]");
    const menu = dropdown.querySelector("[data-dropdown-menu]");
    if (!button || !menu) return;

    // Close any other open dropdowns.
    for (const other of dropdowns) {
      if (other !== dropdown) close(other);
    }

    button.setAttribute("aria-expanded", "true");
    menu.hidden = false;
    dropdown.classList.add("is-open");
  };

  for (const dropdown of dropdowns) {
    const button = dropdown.querySelector("[data-dropdown-button]");
    const menu = dropdown.querySelector("[data-dropdown-menu]");
    if (!button || !menu) continue;

    // Ensure a consistent initial state.
    button.setAttribute("aria-haspopup", "menu");
    button.setAttribute("aria-expanded", "false");
    menu.hidden = true;

    button.addEventListener("click", (event) => {
      event.preventDefault();
      const isOpen = button.getAttribute("aria-expanded") === "true";
      if (isOpen) close(dropdown);
      else open(dropdown);
    });

    // Close after selecting a menu item.
    menu.addEventListener("click", (event) => {
      const item = event.target.closest("a, button, [role='menuitem']");
      if (item) close(dropdown);
    });
  }

  // Close when clicking outside.
  document.addEventListener("click", (event) => {
    for (const dropdown of dropdowns) {
      if (!dropdown.contains(event.target)) close(dropdown);
    }
  });

  // Close on Escape and return focus to the trigger.
  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape") return;

    for (const dropdown of dropdowns) {
      const button = dropdown.querySelector("[data-dropdown-button]");
      if (button?.getAttribute("aria-expanded") === "true") {
        close(dropdown);
        button.focus();
      }
    }
  });
})();
