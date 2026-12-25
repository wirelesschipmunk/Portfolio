(() => {
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

  const maxTilt = 12; // degrees

  for (const card of document.querySelectorAll(".photo-card")) {
    let frame = null;
    let pointerX = 0;
    let pointerY = 0;

    const reset = () => {
      if (frame) {
        cancelAnimationFrame(frame);
        frame = null;
      }
      card.style.setProperty("--tilt-x", "0deg");
      card.style.setProperty("--tilt-y", "0deg");
    };

    const update = () => {
      frame = null;
      const rect = card.getBoundingClientRect();
      const x = (pointerX - rect.left) / rect.width;
      const y = (pointerY - rect.top) / rect.height;

      // Tilt toward the cursor: moving right rotates around Y, moving up around X.
      const rotateY = (x - 0.5) * 2 * maxTilt;
      const rotateX = (0.5 - y) * 2 * maxTilt;

      card.style.setProperty("--tilt-x", `${rotateX.toFixed(2)}deg`);
      card.style.setProperty("--tilt-y", `${rotateY.toFixed(2)}deg`);
    };

    card.addEventListener("pointermove", (event) => {
      if (event.pointerType === "touch") return;
      pointerX = event.clientX;
      pointerY = event.clientY;
      if (!frame) frame = requestAnimationFrame(update);
    });

    card.addEventListener("pointerleave", reset);
    card.addEventListener("pointercancel", reset);
  }
})();
