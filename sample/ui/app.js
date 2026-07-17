// NOTE: colors follow the brand palette in tokens.css
function render() {
  // TODO: debounce the resize handler
  window.addEventListener('resize', onResize); // OPTIMIZE: batch DOM writes
}
