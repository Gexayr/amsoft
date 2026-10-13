(function () {
  var form = document.getElementById('contactForm');
  if (form) {
    var msg = document.getElementById('formMsg');
    form.addEventListener('submit', function (ev) {
      ev.preventDefault();
      var btn = form.querySelector('button[type=submit]');
      btn.disabled = true;
      msg.className = 'msg';
      // Relative URL keeps the request same-origin (amsoft.am vs www.amsoft.am)
      fetch('/submit-contact', { method: 'POST', body: new URLSearchParams(new FormData(form)) })
        .then(function (r) {
          if (!r.ok) return r.text().then(function (t) { throw new Error(t || r.statusText); });
          form.reset();
          msg.textContent = 'Thank you! We received your request and will reply within 24 hours.';
          msg.className = 'msg ok';
          if (window.ym) ym(103233553, 'reachGoal', 'contact_submit');
        })
        .catch(function () {
          msg.innerHTML = 'Sorry, something went wrong. Please e-mail us at <a href="mailto:info@amsoft.am">info@amsoft.am</a>.';
          msg.className = 'msg err';
        })
        .then(function () { btn.disabled = false; });
    });
  }

  // Yandex.Metrika, loaded after the page is interactive so it never delays rendering
  window.addEventListener('load', function () {
    setTimeout(function () {
      (function (m, e, t, r, i, k, a) {
        m[i] = m[i] || function () { (m[i].a = m[i].a || []).push(arguments); };
        m[i].l = 1 * new Date();
        k = e.createElement(t), a = e.getElementsByTagName(t)[0], k.async = 1, k.src = r, a.parentNode.insertBefore(k, a);
      })(window, document, 'script', 'https://mc.yandex.ru/metrika/tag.js', 'ym');
      ym(103233553, 'init', { clickmap: true, trackLinks: true, accurateTrackBounce: true, webvisor: true });
    }, 1500);
  });
})();
