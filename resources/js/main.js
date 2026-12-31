// Bootstrap's ESM entry registers every component's data-bs-* API on import.
import { Tooltip } from 'bootstrap';

// Bootstrap's tooltips are opt-in. Select on data-bs-title rather than
// data-bs-toggle="tooltip" because the delete button's toggle is "modal".
for (const element of document.querySelectorAll('[data-bs-title]')) {
    new Tooltip(element);
}

// Bootstrap's "Varying modal content" pattern: the delete modal is shared, so
// fill in the item from the button that opened it.
document.getElementById('deleteItemModal')?.addEventListener('show.bs.modal', (event) => {
    const button = event.relatedTarget;
    const modal = event.currentTarget;
    modal.querySelector('form').action = button.dataset.deleteUrl;
    modal.querySelector('[data-item-name]').textContent = button.dataset.itemName;
});
