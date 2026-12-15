#!/usr/bin/env python3
"""Build the incident survey pages in French and English from one template.

Run from the repository root: python3 backend/pages/build_incidents.py
It needs Node.js for the country names (Intl.DisplayNames). The choice codes
must match backend/incidents/form.go.
"""
import html
import json
import pathlib
import subprocess

ROOT = pathlib.Path(__file__).resolve().parents[2]
API_URL = "https://survey-api.getruptura.dev/responses"
COUNTRY_CODES = (ROOT / "backend/incidents/countries.go").read_text()

T = {
    "fr": {
        "path": "/incidents/", "thanks_path": "/incidents/merci/", "other": "en",
        "title": "Le dernier incident que vous auriez aimé voir venir",
        "desc": "Enquête anonyme de 5 minutes sur les incidents Kubernetes et OpenShift, pour les équipes plateforme.",
        "intro": [
            "Une enquête anonyme de 5 minutes pour les équipes qui font tourner Kubernetes ou OpenShift.",
            "Nous publierons les résultats agrégés, et nous les enverrons aux participants qui le souhaitent.",
            "Aucune donnée d'entreprise n'est demandée : ni nom de société, ni client, ni détail sensible.",
        ],
        "nav_survey": "Enquête", "switch": "English", "required": "obligatoire", "choose": "Choisissez…",
        "q": {
            "sector": "Secteur", "country": "Pays", "platform": "Plateforme", "platform_hint": "Plusieurs réponses possibles.",
            "clusters": "Nombre de clusters", "incident": "Décrivez le dernier incident marquant sur vos clusters",
            "incident_hint": "Ce qui s'est passé, en quelques phrases. Pas de nom d'entreprise ni de donnée sensible.",
            "scope": "Où s'est-il produit ?", "discovered": "Comment a-t-il été découvert ?",
            "detect_delay": "Délai entre le début de l'incident et sa détection",
            "resolve_delay": "Délai entre la détection et la résolution",
            "resolution": "Comment l'avez-vous résolu ?",
            "warning_signs": "Avec le recul, y avait-il des signes avant-coureurs ?", "warning_detail": "Lesquels ?",
            "helped": "Qu'est-ce qui vous aurait aidé à le voir venir ?",
            "wants_results": "Je veux recevoir les résultats",
            "wants_call": "J'accepte un échange de 20 minutes pour en parler",
            "email": "E-mail", "email_hint": "Utilisé uniquement pour ce que vous avez coché.",
        },
        "opts": {
            "sector": [("bank", "Banque"), ("insurance", "Assurance"), ("telco", "Opérateur / télécom"), ("public", "Secteur public"),
                       ("industry", "Industrie"), ("retail", "Commerce / e-commerce"), ("software", "Éditeur / SaaS"), ("other", "Autre")],
            "platform": [("openshift", "OpenShift"), ("managed", "Kubernetes managé (EKS, AKS, GKE…)"),
                         ("onprem", "Kubernetes on-prem (vanilla, Rancher, Tanzu…)"), ("other", "Autre")],
            "clusters": [("1-5", "1 à 5"), ("6-20", "6 à 20"), ("21-100", "21 à 100"), ("100+", "Plus de 100")],
            "scope": [("pod", "Un pod / une application"), ("node", "Un nœud"), ("namespace", "Un namespace"),
                      ("cluster", "Le cluster entier"), ("multicluster", "Plusieurs clusters"), ("unknown", "Je ne sais pas")],
            "discovered": [("monitoring", "Alerte de monitoring"), ("internal-user", "Un utilisateur interne"), ("customer", "Un client"),
                           ("chance", "Par hasard"), ("other", "Autre")],
            "detect_delay": [("lt5m", "Moins de 5 min"), ("5-30m", "5 à 30 min"), ("30m-2h", "30 min à 2 h"), ("gt2h", "Plus de 2 h"),
                             ("unknown", "Je ne sais pas")],
            "resolve_delay": [("lt30m", "Moins de 30 min"), ("30m-2h", "30 min à 2 h"), ("2h-1d", "2 h à 1 jour"), ("gt1d", "Plus d'un jour")],
            "warning_signs": [("yes", "Oui"), ("no", "Non"), ("unknown", "Je ne sais pas")],
        },
        "submit": "Envoyer mes réponses",
        "privacy": "Vos réponses sont anonymes et stockées en France. Nous ne conservons aucune adresse IP et ce formulaire ne dépose aucun cookie. "
                   "Votre e-mail est facultatif et ne sert qu'à ce que vous avez coché. Les sauvegardes chiffrées sont effacées automatiquement sous 8 semaines. Pour faire supprimer vos réponses, il suffit d'écrire à "
                   '<a href="mailto:contact@getruptura.dev">contact@getruptura.dev</a>.',
        "thanks_title": "Merci", "thanks_line": "Merci, votre réponse est bien arrivée.",
        "thanks_link": "Découvrir Ruptura, qui prévient les pannes Kubernetes et OpenShift avant qu'elles arrivent",
    },
    "en": {
        "path": "/en/incidents/", "thanks_path": "/en/incidents/thanks/", "other": "fr",
        "title": "The last incident you wish you had seen coming",
        "desc": "A 5-minute anonymous survey on Kubernetes and OpenShift incidents, for platform teams.",
        "intro": [
            "A 5-minute anonymous survey for teams who run Kubernetes or OpenShift.",
            "We will publish the combined results, and send them to anyone who asks.",
            "We don't ask for your company name, your customers or anything sensitive.",
        ],
        "nav_survey": "Survey", "switch": "Français", "required": "required", "choose": "Choose…",
        "q": {
            "sector": "Industry", "country": "Country", "platform": "Platform", "platform_hint": "Tick all that apply.",
            "clusters": "How many clusters do you run?", "incident": "Tell us about the last incident that really hurt on your clusters",
            "incident_hint": "What happened, in a few sentences. No company names, nothing sensitive.",
            "scope": "Where did it happen?", "discovered": "How was it found?",
            "detect_delay": "Time from when it started to when it was found",
            "resolve_delay": "Time from when it was found to when it was fixed",
            "resolution": "How did you fix it?",
            "warning_signs": "Looking back, were there warning signs?", "warning_detail": "Which ones?",
            "helped": "What would have helped you see it coming?",
            "wants_results": "Send me the results",
            "wants_call": "I'm happy to talk about it for 20 minutes",
            "email": "Email", "email_hint": "Used only for what you ticked.",
        },
        "opts": {
            "sector": [("bank", "Banking"), ("insurance", "Insurance"), ("telco", "Telecom / network operator"), ("public", "Public sector"),
                       ("industry", "Manufacturing"), ("retail", "Retail / e-commerce"), ("software", "Software / SaaS"), ("other", "Other")],
            "platform": [("openshift", "OpenShift"), ("managed", "Managed Kubernetes (EKS, AKS, GKE…)"),
                         ("onprem", "Kubernetes in your own data centre (vanilla, Rancher, Tanzu…)"), ("other", "Other")],
            "clusters": [("1-5", "1 to 5"), ("6-20", "6 to 20"), ("21-100", "21 to 100"), ("100+", "More than 100")],
            "scope": [("pod", "A pod / an application"), ("node", "A node"), ("namespace", "A namespace"),
                      ("cluster", "The whole cluster"), ("multicluster", "Several clusters"), ("unknown", "I don't know")],
            "discovered": [("monitoring", "A monitoring alert"), ("internal-user", "Someone inside the company"), ("customer", "A customer"),
                           ("chance", "By chance"), ("other", "Other")],
            "detect_delay": [("lt5m", "Under 5 min"), ("5-30m", "5 to 30 min"), ("30m-2h", "30 min to 2 h"), ("gt2h", "More than 2 h"),
                             ("unknown", "I don't know")],
            "resolve_delay": [("lt30m", "Under 30 min"), ("30m-2h", "30 min to 2 h"), ("2h-1d", "2 h to a day"), ("gt1d", "More than a day")],
            "warning_signs": [("yes", "Yes"), ("no", "No"), ("unknown", "I don't know")],
        },
        "submit": "Send my answers",
        "privacy": "Your answers are anonymous and stored in France. We keep no IP address and this form sets no cookie. "
                   "Your email is optional and used only for what you ticked. Encrypted backups are deleted automatically within 8 weeks. To have your answers deleted, just write to "
                   '<a href="mailto:contact@getruptura.dev">contact@getruptura.dev</a>.',
        "thanks_title": "Thank you", "thanks_line": "Thank you, your answer is in.",
        "thanks_link": "See what Ruptura does: it warns you before Kubernetes and OpenShift failures happen",
    },
}

STYLE = """:root{--bg:#f4f5f2;--fg:#18222b;--muted:#4a5763;--line:#d6dad6;--acc:#8a6400;--soft:#ffffff;--err:#b3261e}
@media (prefers-color-scheme:dark){:root{--bg:#11181e;--fg:#e8ecee;--muted:#a3afb8;--line:#26323c;--acc:#f5c02e;--soft:#17212a;--err:#ff8a80;color-scheme:dark}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--fg);font-family:"Schibsted Grotesk","Helvetica Neue",Arial,sans-serif;line-height:1.6;-webkit-font-smoothing:antialiased}
a{color:var(--acc);text-decoration-color:#f0b400;text-underline-offset:3px}nav{border-bottom:1px solid var(--line)}nav .w{display:flex;align-items:center;gap:10px;height:60px}
nav a.brand{display:flex;gap:8px;align-items:center;font-weight:700;color:var(--fg);text-decoration:none}nav .r{margin-left:auto;display:flex;gap:18px;font-size:15px}nav .r a{color:var(--muted);text-decoration:none}
.brand .mark{width:34px;height:14px}.brand .mark path{fill:none;stroke:var(--fg);stroke-width:3}.brand .mark .crack{stroke:#f0b400}
.w{max-width:720px;margin:0 auto;padding:0 20px}h1{font-size:clamp(28px,5vw,40px);line-height:1.15;letter-spacing:-.02em;margin:40px 0 14px}
.intro p{margin:4px 0;color:var(--muted)}form{margin:30px 0}fieldset{border:0;margin:0 0 26px;padding:0}
legend,label.q{display:block;font-weight:600;margin-bottom:8px;padding:0}.req{color:var(--muted);font-weight:400;font-size:13px}
.hint{color:var(--muted);font-size:14px;margin:-4px 0 8px}.opt{display:flex;gap:10px;align-items:flex-start;margin:6px 0}
.opt input{margin-top:5px;accent-color:#f0b400}select,textarea,input[type=email],input[type=text]{width:100%;font:inherit;color:var(--fg);background:var(--soft);border:1px solid var(--line);border-radius:8px;padding:10px 12px}
textarea{min-height:110px;resize:vertical}.err{color:var(--err);font-size:14px;margin-top:6px}.hidden{display:none}
.trap{position:absolute;left:-10000px;width:1px;height:1px;overflow:hidden}
button{font:inherit;font-weight:600;background:#f0b400;color:#18222b;border:0;border-radius:8px;padding:12px 22px;cursor:pointer}button[disabled]{opacity:.6;cursor:wait}
.privacy{color:var(--muted);font-size:14px;border-top:1px solid var(--line);padding-top:18px;margin-top:30px}footer{color:var(--muted);font-size:14px;padding:40px 0 60px}
@media(max-width:480px){nav .r{gap:12px;font-size:14px}}"""

FONTS = ('<link rel="preconnect" href="https://fonts.googleapis.com"><link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>'
         '<link href="https://fonts.googleapis.com/css2?family=Schibsted+Grotesk:wght@400;500;600;700&display=swap" rel="stylesheet">')
GOAT = '<script data-goatcounter="https://getruptura.goatcounter.com/count" async src="//gc.zgo.at/count.js"></script>'
BRAND = ('<a class="brand" href="/"><svg class="mark" viewBox="0 0 38 16" aria-hidden="true"><path d="M1 5 H17"/>'
         '<path class="crack" d="M17 5 L21 11"/><path d="M21 11 H37"/></svg>Ruptura</a>')


def country_names(lang):
    codes = [c.strip('" ,\t') for line in COUNTRY_CODES.splitlines() if line.startswith('\t"') for c in line.split(",") if c.strip('" \t')]
    script = ("const d=new Intl.DisplayNames([%s],{type:'region'});const c=%s;"
              "console.log(JSON.stringify(c.map(x=>[x,d.of(x)]).sort((a,b)=>a[1].localeCompare(b[1],%s))))") % (
        json.dumps(lang), json.dumps(codes), json.dumps(lang))
    return json.loads(subprocess.run(["node", "-e", script], check=True, capture_output=True, text=True).stdout)


def head(t, lang, title, path, noindex=False):
    alt = T[t["other"]]
    robots = '<meta name="robots" content="noindex">' if noindex else ""
    return (f'<!doctype html>\n<html lang="{lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">\n'
            f'<title>{html.escape(title)} | Ruptura</title><meta name="description" content="{html.escape(t["desc"])}">{robots}\n'
            f'<link rel="canonical" href="https://getruptura.dev{path}">'
            f'<link rel="alternate" hreflang="{lang}" href="https://getruptura.dev{t["path"]}">'
            f'<link rel="alternate" hreflang="{t["other"]}" href="https://getruptura.dev{alt["path"]}">\n'
            f'<meta property="og:title" content="{html.escape(title)}"><meta property="og:description" content="{html.escape(t["desc"])}">'
            f'<meta property="og:url" content="https://getruptura.dev{path}"><meta property="og:image" content="https://getruptura.dev/og.png">'
            f'<meta name="twitter:card" content="summary_large_image">\n'
            f'<link rel="icon" type="image/png" href="/favicon.png">{FONTS}\n<style>\n{STYLE}</style></head><body>\n')


def nav(t, other_path):
    return (f'<nav><div class="w">{BRAND}<div class="r"><a href="/blog/">Blog</a><a href="https://docs.getruptura.dev/">Docs</a>'
            f'<a class="lang-switch" data-goatcounter-click="incidents-lang" href="{other_path}" hreflang="{t["other"]}">{t["switch"]}</a></div></div></nav>\n')


def options(name, items, kind):
    return "".join(f'<label class="opt"><input type="{kind}" name="{name}" value="{v}"> <span>{html.escape(label)}</span></label>'
                   for v, label in items)


def field(t, name, body, required, hint="", legend=True):
    q = t["q"][name]
    req = f' <span class="req">({t["required"]})</span>' if required else ""
    hint_html = f'<p class="hint" id="{name}-hint">{html.escape(hint)}</p>' if hint else ""
    title = f'<legend>{html.escape(q)}{req}</legend>' if legend else f'<label class="q" for="{name}">{html.escape(q)}{req}</label>'
    return f'<fieldset data-field="{name}">{title}{hint_html}{body}<p class="err hidden" role="alert"></p></fieldset>\n'


def survey(lang):
    t = T[lang]
    o = t["opts"]
    countries = "".join(f'<option value="{c}">{html.escape(n)}</option>' for c, n in country_names(lang))
    fields = [
        field(t, "sector", options("sector", o["sector"], "radio"), True),
        field(t, "country", f'<select id="country" name="country" required><option value="">{t["choose"]}</option>{countries}</select>', True, legend=False),
        field(t, "platform", options("platform", o["platform"], "checkbox"), True, t["q"]["platform_hint"]),
        field(t, "clusters", options("clusters", o["clusters"], "radio"), True),
        field(t, "incident", '<textarea id="incident" name="incident" maxlength="4000" required aria-describedby="incident-hint"></textarea>',
              True, t["q"]["incident_hint"], legend=False),
        field(t, "scope", options("scope", o["scope"], "radio"), True),
        field(t, "discovered", options("discovered", o["discovered"], "radio"), True),
        field(t, "detect_delay", options("detect_delay", o["detect_delay"], "radio"), True),
        field(t, "resolve_delay", options("resolve_delay", o["resolve_delay"], "radio"), True),
        field(t, "resolution", '<textarea id="resolution" name="resolution" maxlength="4000"></textarea>', False, legend=False),
        field(t, "warning_signs", options("warning_signs", o["warning_signs"], "radio")
              + f'<div id="warning-detail" class="hidden"><label class="q" for="warning_detail">{t["q"]["warning_detail"]}</label>'
                '<input type="text" id="warning_detail" name="warning_detail" maxlength="1000"></div>', False),
        field(t, "helped", '<textarea id="helped" name="helped" maxlength="4000"></textarea>', False, legend=False),
        '<fieldset data-field="consent">'
        f'<label class="opt"><input type="checkbox" name="wants_results" id="wants_results"> <span>{t["q"]["wants_results"]}</span></label>'
        f'<label class="opt"><input type="checkbox" name="wants_call" id="wants_call"> <span>{t["q"]["wants_call"]}</span></label></fieldset>\n',
        f'<div id="email-box" class="hidden">' + field(t, "email", '<input type="email" id="email" name="email" maxlength="254" autocomplete="email">',
                                                         True, t["q"]["email_hint"], legend=False) + '</div>',
    ]
    page = head(t, lang, t["title"], t["path"]) + nav(t, T[t["other"]]["path"])
    page += f'<main class="w"><h1>{html.escape(t["title"])}</h1><div class="intro">' + "".join(f"<p>{html.escape(p)}</p>" for p in t["intro"]) + "</div>\n"
    page += (f'<form id="survey" method="post" action="{API_URL}" novalidate>\n<input type="hidden" name="lang" value="{lang}">'
             '<input type="hidden" name="ref" id="ref">'
             '<div class="trap" aria-hidden="true"><label>Website <input type="text" name="website" tabindex="-1" autocomplete="off"></label></div>\n')
    page += "".join(fields)
    page += f'<p class="err hidden" id="form-error" role="alert"></p><button type="submit">{t["submit"]}</button>\n</form>\n'
    page += f'<p class="privacy">{t["privacy"]}</p></main>\n'
    page += f'<footer class="w">© 2026 Ruptura · <a href="/">getruptura.dev</a></footer>\n{GOAT}\n<script src="/incidents/survey.js"></script>\n</body></html>\n'
    return page


def thanks(lang):
    t = T[lang]
    page = head(t, lang, t["thanks_title"], t["thanks_path"], noindex=True) + nav(t, T[t["other"]]["thanks_path"])
    page += (f'<main class="w"><h1>{html.escape(t["thanks_title"])}</h1><p>{html.escape(t["thanks_line"])}</p>'
             f'<p><a data-goatcounter-click="incidents-thanks-home" href="/">{html.escape(t["thanks_link"])} →</a></p></main>\n')
    page += f'<footer class="w">© 2026 Ruptura · <a href="/">getruptura.dev</a></footer>\n{GOAT}\n<script src="/incidents/survey.js"></script>\n</body></html>\n'
    return page


def write(path, content):
    target = ROOT / path.strip("/") / "index.html"
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(content)
    print("wrote", target.relative_to(ROOT))


if __name__ == "__main__":
    for lang in ("fr", "en"):
        write(T[lang]["path"], survey(lang))
        write(T[lang]["thanks_path"], thanks(lang))
