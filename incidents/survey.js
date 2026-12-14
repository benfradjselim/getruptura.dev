// Incident survey: keeps ?ref= until the answer is sent, shows the e-mail and
// warning-detail fields only when needed, and sends the form to the survey API.
(function () {
  var lang = document.documentElement.lang === "fr" ? "fr" : "en";
  var MSG = {
    fr: {
      required: "Ce champ est obligatoire.", invalid: "Cette valeur n'est pas acceptée.",
      email: "Indiquez un e-mail valide pour ce que vous avez coché.", long: "Ce texte est trop long.",
      busy: "Trop de réponses en ce moment, réessayez dans quelques minutes.",
      server: "Le serveur n'a pas pu enregistrer votre réponse. Réessayez plus tard ou écrivez à contact@getruptura.dev.",
      check: "Certaines réponses manquent, voir plus haut."
    },
    en: {
      required: "This field is required.", invalid: "This value is not accepted.",
      email: "Please give a valid email for what you ticked.", long: "This text is too long.",
      busy: "Too many answers right now, please try again in a few minutes.",
      server: "The server could not save your answer. Please try again later or write to contact@getruptura.dev.",
      check: "Some answers are missing, see above."
    }
  }[lang];
  var REF = /^[a-z0-9-]{1,32}$/;

  function storedRef() {
    var ref = (new URLSearchParams(location.search).get("ref") || "").toLowerCase();
    try {
      if (REF.test(ref)) sessionStorage.setItem("ruptura-survey-ref", ref);
      else ref = sessionStorage.getItem("ruptura-survey-ref") || "";
    } catch (e) { /* storage blocked: keep the ref of this URL only */ }
    return REF.test(ref) ? ref : "";
  }

  var ref = storedRef();
  var switcher = document.querySelector(".lang-switch");
  if (switcher && ref) switcher.href = switcher.getAttribute("href") + "?ref=" + ref;

  var form = document.getElementById("survey");
  if (!form) return;
  document.getElementById("ref").value = ref;

  var emailBox = document.getElementById("email-box");
  var email = document.getElementById("email");
  var results = document.getElementById("wants_results");
  var call = document.getElementById("wants_call");
  function toggleEmail() {
    var needed = results.checked || call.checked;
    emailBox.classList.toggle("hidden", !needed);
    email.required = needed;
  }
  results.addEventListener("change", toggleEmail);
  call.addEventListener("change", toggleEmail);

  var detail = document.getElementById("warning-detail");
  form.querySelectorAll('input[name="warning_signs"]').forEach(function (radio) {
    radio.addEventListener("change", function () { detail.classList.toggle("hidden", radio.value !== "yes" || !radio.checked); });
  });

  function showError(field, text) {
    var box = form.querySelector('[data-field="' + field + '"] .err');
    if (!box) box = document.getElementById("form-error");
    box.textContent = text;
    box.classList.remove("hidden");
  }
  function clearErrors() {
    form.querySelectorAll(".err").forEach(function (e) { e.textContent = ""; e.classList.add("hidden"); });
  }
  function clearFieldError(event) {
    var box = event.target.closest("[data-field]");
    var err = box && box.querySelector(".err");
    if (err) { err.textContent = ""; err.classList.add("hidden"); }
    if (!form.querySelector("[data-field] .err:not(.hidden)")) document.getElementById("form-error").classList.add("hidden");
  }
  form.addEventListener("input", clearFieldError);
  form.addEventListener("change", clearFieldError);
  function messageFor(field, message) {
    if (field === "email") return MSG.email;
    if (message === "required") return MSG.required;
    if (message === "too long") return MSG.long;
    return MSG.invalid;
  }

  // Required fields, checked here first so most mistakes need no round trip.
  var REQUIRED = ["sector", "country", "platform", "clusters", "incident", "scope", "discovered", "detect_delay", "resolve_delay"];
  function localErrors(data) {
    var errors = REQUIRED.filter(function (name) { return !(data.get(name) || "").trim(); });
    if ((results.checked || call.checked) && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.value.trim())) errors.push("email");
    return errors;
  }

  var button = form.querySelector("button[type=submit]");
  form.addEventListener("submit", function (event) {
    event.preventDefault();
    clearErrors();
    var data = new FormData(form);
    var missing = localErrors(data);
    if (missing.length) {
      missing.forEach(function (name) { showError(name, name === "email" ? MSG.email : MSG.required); });
      showError("form", MSG.check);
      form.querySelector('[data-field="' + missing[0] + '"]').scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }
    button.disabled = true;
    fetch(form.action, {
      method: "POST",
      headers: { "Accept": "application/json" },
      body: new URLSearchParams(data)
    }).then(function (res) {
      return res.json().then(function (body) { return { status: res.status, body: body }; });
    }).then(function (r) {
      if (r.body.ok) {
        if (window.goatcounter && goatcounter.count) goatcounter.count({ path: "incidents-submit-" + lang, title: "survey answer", event: true });
        location.href = r.body.redirect;
        return;
      }
      button.disabled = false;
      if (r.status === 429) return showError("form", MSG.busy);
      if (r.status >= 500) return showError("form", MSG.server);
      (r.body.errors || []).forEach(function (e) { showError(e.field, messageFor(e.field, e.message)); });
      showError("form", MSG.check);
    }).catch(function () {
      button.disabled = false;
      showError("form", MSG.server);
    });
  });
})();
