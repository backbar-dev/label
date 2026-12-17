// The app signals a change. Read new entries for the open conversation only.
document.addEventListener("alpine:init", () => {
  Alpine.data("replyLog", () => {
    let log, entries
    const atEnd = () => log.scrollHeight - log.clientHeight - log.scrollTop <= 2
    return {
      unread: false,
      get jumpClass() { return this.unread ? "reply-unread" : "" },

      receive(event) {
        if (event.detail?.id === this.$root.dataset.thread) {
          entries.dispatchEvent(new Event("arrivals", {bubbles: true}))
        }
      },

      reading() {
        if (atEnd()) this.unread = false
      },

      jump() {
        log.focus({preventScroll: true})
        log.scrollTop = log.scrollHeight
        this.unread = false
      },

      init() {
        log = this.$root.querySelector(".reply-window")
        entries = log.querySelector("ol")
        const error = this.$root.querySelector("[role=alert]")
        this.$nextTick(() => { log.scrollTop = log.scrollHeight })

        // A second signal can arrive during the first read. Start from the
        // last entry actually displayed when the queued request goes out.
        entries.addEventListener("htmx:configRequest", ({detail}) => {
          const url = new URL(detail.path, location.href)
          const last = entries.lastElementChild
          if (last) url.searchParams.set("after", last.dataset.entry)
          detail.path = url.href
        })
        entries.addEventListener("htmx:beforeRequest", ({detail: {xhr}}) => {
          xhr.timeout = 10000
          xhr.addEventListener("loadend", () => {
            error.hidden = xhr.status === 200 || xhr.status === 204
          }, {once: true})
        })
        entries.addEventListener("htmx:beforeSwap", event => {
          if (event.detail.xhr.status !== 200) {
            event.detail.shouldSwap = false
            return
          }
          const follow = atEnd()
          const last = entries.lastElementChild
          entries.addEventListener("htmx:afterSwap", () => {
            if (last === entries.lastElementChild) return
            if (follow) log.scrollTop = log.scrollHeight
            else this.unread = true
          }, {once: true})
        })
      }
    }
  })
})
