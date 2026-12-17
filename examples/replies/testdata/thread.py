"""A local host for the conversation. Incoming notices come from the browser test."""
import shutil
import sys
from contextlib import contextmanager
from pathlib import Path
from tempfile import TemporaryDirectory

HERE = Path(__file__).resolve().parents[1]
RECORDS = HERE.parent / "records"
sys.path.insert(0, str(RECORDS / "testdata"))
from fixture import Exhibits, fixture


class Conversations(Exhibits):
    def __init__(self, pack="chartroom"):
        super().__init__(pack)
        self.rows = {"83": ("Lighting", "Studio"), "86": ("Lighting", "East wing"),
                     "90": ("Frames", "Workshop")}
        self.messages = {k: [] for k in self.rows}
        self.reads = []
        for location in ("Entrance", "West wall", "South wall", "Ceiling", "Display cabinet"):
            self.add("86", "Committee", location + " checked.")
        self.add("86", "Member", "Is there a spare lamp?")
        self.add("83", "Committee", "The studio delivery is due on Friday.")

    def add(self, key, author, text):
        messages = self.messages[key]
        n = len(messages) + 1
        stamp = f"09:{n:02d}"
        messages.append(dict(ID=str(n), Author=author, Timestamp=stamp, Time=stamp, Text=text))

    def updates(self, query):
        self.reads.append(query)
        return dict(Messages=self.messages[query["id"]][int(query.get("after", 0)):])

    def outcome(self, key):
        return "Open"

    def validate(self, values):
        return {} if values.get("reply", "").strip() else {"reply": "Enter a reply."}

    def facts(self, key):
        return []

    def response(self, params, post):
        key = params.get("id")
        sent = post and not self.validate(params)
        if sent:
            self.add(key, "Member", params["reply"])
        page = super().response(params, post)
        page.update(Title="Conversations", Purpose="", Illustration="", BackLabel="Back to conversations",
                    ResultLabel=f'{len(page["Rows"])} conversations', Overview=None, Create=None,
                    Empty="No matching conversations.")
        page["Finder"].update(SearchLabel="Conversation", Filters=None)
        if detail := page["Detail"]:
            receipt = "Reply sent." if sent else ""
            thread = dict(ID=key, Title="Messages", URL=f"/updates?id={key}", Messages=self.messages[key],
                          Receipt=receipt, Latest="Latest", ReadError="Messages could not be refreshed.")
            reply = dict(Name="reply", Label="Reply", Value="" if sent else params.get("reply", ""),
                         Error="Enter a reply." if post and not sent else "", First=post and not sent)
            detail.update(Fields=dict(Thread=thread, Reply=reply), SubmitLabel="Send reply",
                          Confirmation=receipt, Saved=False, Cancel=None)
        return page


@contextmanager
def conversation(vendor, model):
    with TemporaryDirectory() as tmp:
        page = Path(tmp)
        for name in ("page.html", "controls.html"):
            shutil.copy(RECORDS / name, page / name)
        shutil.copy(HERE / "fields.html", page / "fields.html")
        for ext in ("css", "js"):
            name = "records." + ext
            (page / name).write_bytes((RECORDS / name).read_bytes() + b"\n" + (HERE / ("replies." + ext)).read_bytes())
        with fixture(vendor, model, page, updates=model.updates) as url:
            yield url
