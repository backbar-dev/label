"""A disposable browser fixture. Everything, including the write count, lives in memory."""
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from mimetypes import guess_type
from pathlib import Path
from subprocess import run
from tempfile import TemporaryDirectory
from threading import Thread
from urllib.parse import parse_qsl, urlencode, urlsplit
import argparse
import json
import time

HERE = Path(__file__).resolve().parents[1]
LABEL = HERE.parents[1]
PACKS = ("chartroom", "sailcloth", "helm", "harbour-glass", "drydock", "atlas")


class Exhibits:
    def __init__(self, pack):
        self.pack = pack
        self.rows = {"83": ("Willow", "Reading room"), "86": ("Willow", "East wing"),
                     "90": ("Still life", "Atrium"), "92": ("Orchard", "Garden room")}
        self.evidence = {}
        self.values = {}
        self.versions = {}
        self.next_id = 95
        self.posts = []
        self.writes = []
        self.delay = 0
        self.drop = False

    def fields(self, values, error):
        return dict(Decision=dict(Name="decision", Label="Decision", Value=values.get("decision", ""),
                                  Options=[dict(Value=v, Label=v) for v in ("Display", "Defer")],
                                  Error=error.get("decision"), First="decision" in error),
                    Note=dict(Name="note", Label="Note", Value=values.get("note", ""),
                              Error=error.get("note"), First="note" in error))

    def validate(self, values):
        if values.get("decision") not in ("Display", "Defer"):
            return {"decision": "Choose a decision."}
        if values["decision"] == "Defer" and not values.get("note", "").strip():
            return {"note": "Give a reason for deferring."}
        return {}

    def outcome(self, key):
        return self.values.get(key, {}).get("decision", "Awaiting review")

    def facts(self, key):
        return [dict(Label="Decision", Value=self.outcome(key)),
                dict(Label="Note", Value=self.values[key].get("note", ""))]

    def response(self, params, post):
        key, mode = params.get("id"), params.get("mode")
        query, group = params.get("q", ""), params.get("filter", "")
        filters = dict(q=query, filter=group)

        def url(**kw):
            return "/?" + urlencode({**filters, **kw})

        def matches(k):
            return (query.casefold() in " ".join(self.rows[k]).casefold() and
                    (not group or self.outcome(k) == group))

        error, notice, origin = {}, "", params.get("origin")
        if post:
            self.posts.append(params)
            time.sleep(self.delay)
            if mode == "remove":
                del self.rows[key]
                self.writes.append(("remove", key))
                key = None
                origin = next((k for k in self.rows if matches(k)), None)
            else:
                error = self.validate(params)
                if not error:
                    if key == "new":
                        key = str(self.next_id)
                        self.next_id += 1
                        self.rows[key] = ("New exhibit", "Gallery")
                    self.values[key] = params
                    self.versions[key] = self.versions.get(key, 0) + 1
                    self.writes.append(("save", key))
                    notice, mode = "Decision recorded.", None
        rows = [dict(Title=t, Summary=s, Marker=k, Meta=self.outcome(k), URL=url(id=k),
                     Current=k == key, ReturnFocus=k == origin)
                for k, (t, s) in self.rows.items() if matches(k)]
        detail = None
        if key:
            title, summary = self.rows.get(key, ("New exhibit", "Gallery"))
            mode = mode or ("read" if key in self.values else "edit")
            detail = dict(ID=key, Version=str(self.versions.get(key, 0)), Title=title, Summary=summary,
                          Marker=key if key != "new" else "", Meta=self.outcome(key),
                          Saved=mode == "read", Confirmation=notice, Action="/save", Evidence=self.evidence.get(key),
                          Hidden=[dict(Name=k, Value=v) for k, v in dict(filters, id=key, mode=mode).items()],
                          Fields=self.fields(params if error else self.values.get(key, {}), error),
                          Values=self.facts(key) if key in self.values else [],
                          Removing=mode == "remove", Warning="Remove this exhibit?" if mode == "remove" else "",
                          SubmitLabel="Remove" if mode == "remove" else "Record decision",
                          Changed="This record changed. Compare your earlier draft below.",
                          Unconfirmed="No confirmation. Check the record before saving again.",
                          Cancel=dict(Label="Cancel", URL=url(id=key) if key in self.values else url(origin=key)),
                          Edit=dict(Label="Revise", URL=url(id=key, mode="edit")),
                          Remove=dict(Label="Remove", URL=url(id=key, mode="remove")))
        def count(decision):
            return sum(self.outcome(k) == decision for k in self.rows)

        return dict(Language="en", Organisation="Community gallery", Pack=self.pack,
                    Mark=f"/label/brands/{self.pack}/icon.svg", Title="Exhibits",
                    Illustration={"chartroom": "/catalogue.svg", "sailcloth": "/collection.svg"}.get(self.pack),
                    Purpose="Review each exhibit and record a decision.",
                    Finder=dict(URL="/", SearchLabel="Exhibit", Query=query, SubmitLabel="Search",
                                FilterLabel="Show", ReturnSearch=bool(origin and not any(r["ReturnFocus"] for r in rows)),
                                Filters=[dict(Value=v, Label=v or "All", Selected=v == group)
                                         for v in ("", "Display", "Defer")]),
                    Create=dict(Label="Add exhibit", URL=url(id="new")),
                    ReadError="Could not load the records. Try again.",
                    ResultLabel=f"{len(rows)} of {len(self.rows)} exhibits", Empty="No matching exhibits.",
                    Overview=dict(Title="Review progress", Values=[dict(Label=v, Value=count(v))
                                  for v in ("Awaiting review", "Display", "Defer")]),
                    Rows=rows, Detail=detail, BackLabel="Back to exhibits", BackURL=url(origin=key))


@contextmanager
def fixture(vendor, model, directory=HERE, port=0, *, updates=None, extra_assets=None, templates=(),
            partial="bb-records"):
    """Serve only the test files and the app's two local libraries."""
    assets = {"/vendor/"+name: vendor / name for name in ("htmx.min.js", "alpine-csp.min.js")}
    assets.update({"/"+name: directory / name for name in ("records.css", "records.js")})
    for path in (HERE / "testdata/art").glob("*.svg"):
        assets["/" + path.name] = path
    for sub in ("ui", "brands/fonts", "brands/" + model.pack):
        for path in (LABEL / sub).iterdir():
            if path.suffix in (".css", ".woff2", ".svg"):
                assets["/label/"+str(path.relative_to(LABEL))] = path
    if extra_assets:
        assets.update(extra_assets)
    for path in assets.values():
        if not path.is_file():
            raise FileNotFoundError(path)

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass

        def do_GET(self):
            target = urlsplit(self.path)
            if target.path in assets:
                path = assets[target.path]
                self.reply(path.read_bytes(), guess_type(path.name)[0])
            elif target.path == "/updates" and updates:
                self.send_template("reply-entries", updates(dict(parse_qsl(target.query))), 200)
            elif target.path == "/":
                self.render(target.query, False)
            else:
                self.send_error(404)

        def do_POST(self):
            if self.path != "/save":
                return self.send_error(404)
            self.render(self.rfile.read(int(self.headers["Content-Length"])).decode(), True)

        def render(self, query, post):
            data = model.response(dict(parse_qsl(query, keep_blank_values=True)), post)
            if post and model.drop:
                model.drop = False
                self.close_connection = True
                return
            name = partial if self.headers.get("HX-Request") == "true" else "page"
            invalid = post and data["Detail"] and not (data["Detail"]["Saved"] or data["Detail"]["Confirmation"])
            self.send_template(name, data, 422 if invalid else 200)

        def send_template(self, name, data, status):
            html = run([render, name, *templates], cwd=directory, input=json.dumps(data).encode(), capture_output=True)
            if html.returncode:
                raise RuntimeError(html.stderr.decode())
            self.reply(html.stdout, "text/html; charset=utf-8", status)

        def reply(self, body, mime, status=200):
            self.send_response(status)
            self.send_header("Content-Type", mime)
            if mime.startswith("text/html"):
                self.send_header("Vary", "HX-Request")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            try:
                self.wfile.write(body)
            except (ConnectionResetError, BrokenPipeError):
                pass

    class TestServer(ThreadingHTTPServer):
        request_queue_size = 64

    with TemporaryDirectory() as tmp:
        render = Path(tmp) / "render"
        run(["go", "build", "-o", render, "./testdata/render.go"], cwd=HERE, check=True)
        with TestServer(("127.0.0.1", port), Handler) as server:
            thread = Thread(target=server.serve_forever, daemon=True)
            thread.start()
            try:
                yield f"http://127.0.0.1:{server.server_port}/"
            finally:
                server.shutdown()
                thread.join()


def hanging_plan(pack):
    model = Exhibits(pack)
    for key, frame, space in [("83", 54, 62), ("86", 63, 60), ("90", 45, 80), ("92", 60, 72)]:
        model.evidence[key] = [dict(Label="Frame width", Value=f"{frame} cm"),
                               dict(Label="Wall space", Value=f"{space} cm")]
    return model


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path, help="Gas checkout with the local HTMX and Alpine CSP files")
    parser.add_argument("--pack", choices=PACKS, default="chartroom")
    parser.add_argument("--port", type=int, default=0)
    args = parser.parse_args()
    with fixture(args.gas.resolve() / "internal/web/static/js/vendor", hanging_plan(args.pack), port=args.port) as address:
        print(address, flush=True)
        try:
            while True:
                time.sleep(3600)
        except KeyboardInterrupt:
            pass
