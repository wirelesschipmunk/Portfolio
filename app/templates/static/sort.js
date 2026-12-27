(() => {
  const grid = document.querySelector("[data-photo-grid]");
  const buttons = Array.from(document.querySelectorAll("[data-sort]"));
  if (!grid || buttons.length === 0) return;

  const cards = Array.from(grid.querySelectorAll(".photo-card"));
  const originalIndex = new Map(cards.map((card, index) => [card, index]));

  let activeSort = "random";
  let descending = false;
  let randomOrder = [];

  const shuffle = (items) => {
    const copy = items.slice();
    for (let i = copy.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [copy[i], copy[j]] = [copy[j], copy[i]];
    }
    return copy;
  };

  const valueFor = (card, kind) => {
    const value = Number(card.getAttribute(`data-${kind}`) ?? 0);
    return Number.isFinite(value) ? value : 0;
  };

  const compareBy = (kind) => (a, b) => {
    const aValue = valueFor(a, kind);
    const bValue = valueFor(b, kind);
    const direction = descending ? -1 : 1;

    if (aValue !== bValue) {
      return (aValue - bValue) * direction;
    }
    return (originalIndex.get(a) - originalIndex.get(b)) * direction;
  };

  const render = () => {
    let ordered;
    if (activeSort === "random") {
      ordered = randomOrder.slice();
    } else {
      ordered = cards.slice().sort(compareBy(activeSort));
    }

    const fragment = document.createDocumentFragment();
    for (const card of ordered) {
      fragment.appendChild(card);
    }
    grid.replaceChildren(fragment);
    grid.classList.toggle("grid-flow-row-dense", activeSort === "random");

    for (const button of buttons) {
      const active = button.dataset.sort === activeSort;
      button.classList.toggle("is-active", active);
      button.setAttribute("aria-pressed", String(active));
      if (active && activeSort !== "random") {
        button.dataset.direction = descending ? "desc" : "asc";
      } else {
        delete button.dataset.direction;
      }
    }
  };

  for (const button of buttons) {
    button.addEventListener("click", () => {
      const sort = button.dataset.sort;
      if (sort === "random") {
        activeSort = "random";
        randomOrder = shuffle(cards);
      } else if (sort === activeSort) {
        descending = !descending;
      } else {
        activeSort = sort;
        descending = true;
      }
      render();
    });
  }

  randomOrder = shuffle(cards);
  render();
})();
