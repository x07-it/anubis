document.addEventListener("click", function (event) {
  if (!(event.target instanceof Element)) return;
  const control = event.target.closest("button[data-cyber-dialog]");
  if (!control) return;
  const dialog = document.getElementById(control.dataset.cyberDialog);
  if (!dialog || typeof dialog.showModal !== "function") return;

  if (!dialog.open) dialog.showModal();
});
