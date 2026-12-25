// The app signals a change. Read new entries for the open conversation only.
document.addEventListener("alpine:init", () => {
  Alpine.data("replyLog", () => {
    let log, entries
    const atEnd = () => log.scrollHeight - log.clientHeight - log.scrollTop <= 2
    const read = () => entries.dispatchEvent(new Event("arrivals", {bubbles: true}))
    return {
      unread: false,
      get jumpClass() { return this.unread ? "reply-unread" : "" },

      receive(event) {
        if (event.detail?.id === this.$root.dataset.thread) read()
      },

      retry(event) {
        // A tap in WebKit can leave focus on the page instead of the button.
        event.currentTarget.focus({preventScroll: true})
        read()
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
        const recovery = this.$root.querySelector(".reply-recovery")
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
            const ok = xhr.status === 200 || xhr.status === 204
            if (recovery.hidden === ok) return
            if (ok && recovery.contains(document.activeElement)) log.focus({preventScroll: true})
            // Keep the newest reply in view as the retry row takes space.
            const follow = atEnd()
            recovery.hidden = ok
            if (follow) log.scrollTop = log.scrollHeight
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
