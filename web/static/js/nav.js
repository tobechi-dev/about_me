// Responsive header navigation. The class is applied while the document is
// parsed so the mobile panel starts collapsed, while a no-JavaScript page
// keeps the stacked links visible. The stylesheet owns all motion; this script
// only toggles state and accessibility attributes.
(function () {
  "use strict";

  document.documentElement.classList.add("has-js");

  function init() {
    var toggle = document.getElementById("site-menu-toggle");
    var panel = document.getElementById("site-menu");
    if (!toggle || !panel) return;

    panel.toggleAttribute("inert", true);

    var desktop = window.matchMedia("(min-width: 48rem)");

    function isOpen() {
      return toggle.getAttribute("aria-expanded") === "true";
    }

    function setOpen(open) {
      toggle.setAttribute("aria-expanded", open ? "true" : "false");
      toggle.setAttribute("aria-label", open ? "Close menu" : "Open menu");
      panel.classList.toggle("is-open", open);
      panel.toggleAttribute("inert", !open);
    }

    toggle.addEventListener("click", function () {
      setOpen(!isOpen());
    });

    // Close after selecting a destination. The link's default navigation still
    // proceeds; removing the open class mid-transition is safe because CSS
    // transitions reverse from the current computed values.
    panel.addEventListener("click", function (event) {
      var target = event.target;
      if (target && typeof target.closest === "function" && target.closest("a[href]")) {
        setOpen(false);
      }
    });

    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && isOpen()) {
        setOpen(false);
        toggle.focus();
      }
    });

    document.addEventListener("click", function (event) {
      if (!isOpen()) return;
      if (panel.contains(event.target) || toggle.contains(event.target)) return;
      setOpen(false);
    });

    function closeOnDesktop(event) {
      if (event.matches && isOpen()) setOpen(false);
    }

    if (typeof desktop.addEventListener === "function") {
      desktop.addEventListener("change", closeOnDesktop);
    } else if (typeof desktop.addListener === "function") {
      desktop.addListener(closeOnDesktop);
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
