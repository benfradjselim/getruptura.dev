// Copy buttons of the summit page.
document.querySelectorAll('.cmd button').forEach(button => button.addEventListener('click', async () => {
  try {
    await navigator.clipboard.writeText(button.parentNode.childNodes[1].textContent.trim());
    button.textContent = 'Copié';
  } catch {
    button.textContent = 'À sélectionner';
  }
  setTimeout(() => { button.textContent = 'Copier' }, 1500);
}));
