import 'bootstrap/dist/js/bootstrap.bundle.min.js';

// Bootstrap's "Varying modal content" pattern: the delete modal is shared, so
// fill in the item from the button that opened it.
document.getElementById('deleteItemModal')?.addEventListener('show.bs.modal', (event) => {
    const button = event.relatedTarget;
    const modal = event.currentTarget;
    modal.querySelector('form').action = button.dataset.deleteUrl;
    modal.querySelector('[data-item-name]').textContent = button.dataset.itemName;
});
