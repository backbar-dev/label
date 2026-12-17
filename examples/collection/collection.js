// Both links have ordinary destinations when the enhancement is unavailable.
document.addEventListener("alpine:init", () => {
  Alpine.data("collectionView", () => ({
    init() {
      this.$root.querySelector("a").setAttribute("aria-haspopup", "dialog")
    },
    open(event) {
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
      event.preventDefault()
      this.$root.querySelector("dialog").showModal()
    },
    close() {
      this.$root.querySelector("dialog").close()
    },
    returnFocus() {
      if (this.$root.isConnected) this.$root.querySelector("a").focus({preventScroll: true})
    }
  }))
})
