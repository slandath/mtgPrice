# Form Validation Approaches

Compare Bootstrap's three validation approaches to choose the right one for your use case.

## Approach Comparison

| Aspect | Browser Default | Bootstrap Custom | Server-Side |
|--------|-----------------|------------------|-------------|
| **Feedback appearance** | Browser-native popups | Bootstrap-styled inline messages | Bootstrap-styled inline messages |
| **When validates** | On submit | On submit (after `was-validated`) | After server response |
| **JavaScript required** | No | Yes (to add `was-validated`) | Yes (AJAX) or full page reload |
| **Customizable messages** | Limited (via `setCustomValidity`) | Full control | Full control |
| **Works without JS** | Yes | No | Yes (with page reload) |
| **Best for** | Simple forms, progressive enhancement | Most production forms | Complex validation, database checks |

A `novalidate` attribute in the markup disables native validation even when JavaScript does not run. To keep a native fallback, set `form.noValidate = true` from the script instead.

## Browser Default Validation

Uses HTML5 constraint validation with browser-native feedback UI.

```html
<form>
  <input type="email" required>
  <input type="text" pattern="[A-Za-z]{3,}" title="3+ letters">
  <button type="submit">Submit</button>
</form>
```

**Pros:**

- Zero JavaScript required
- Accessible by default
- Consistent with platform conventions

**Cons:**

- Inconsistent styling across browsers
- Limited message customization
- Cannot style the validation popups

## Bootstrap Custom Validation

Uses Bootstrap's `.is-valid`/`.is-invalid` classes with styled feedback messages.

```html
<form class="needs-validation" novalidate>
  <div class="mb-3">
    <label for="email" class="form-label">Email</label>
    <input type="email" class="form-control" id="email" data-error-id="emailError" required>
    <div class="valid-feedback">Looks good!</div>
    <div id="emailError" class="invalid-feedback">Please enter a valid email.</div>
  </div>
  <button type="submit" class="btn btn-primary">Submit</button>
</form>

<script>
(function () {
  'use strict';
  // Reference the error message only while the field is invalid
  function syncError(field) {
    var errorId = field.dataset.errorId;
    var invalid = !field.validity.valid;
    var ids = (field.getAttribute('aria-describedby') || '').split(' ').filter(function (id) {
      return id && id !== errorId;
    });
    if (invalid) ids.push(errorId);
    if (ids.length) field.setAttribute('aria-describedby', ids.join(' '));
    else field.removeAttribute('aria-describedby');
    if (invalid) field.setAttribute('aria-invalid', 'true');
    else field.removeAttribute('aria-invalid');
  }
  document.querySelectorAll('.needs-validation').forEach(function (form) {
    function syncErrors() {
      if (form.classList.contains('was-validated')) {
        form.querySelectorAll('[data-error-id]').forEach(syncError);
      }
    }
    form.addEventListener('input', syncErrors);
    form.addEventListener('change', syncErrors);
    form.addEventListener('submit', function (event) {
      if (!form.checkValidity()) {
        event.preventDefault();
        event.stopPropagation();
      }
      form.classList.add('was-validated');
      syncErrors();
    }, false);
  });
})();
</script>
```

**Key points:**

- Add `novalidate` to `<form>` to disable browser validation UI
- Add `.needs-validation` for JavaScript targeting
- JavaScript adds `.was-validated` on submit to show feedback
- Validation feedback only shows after `.was-validated` is applied

**Pros:**

- Consistent styling across browsers
- Full control over messages
- Matches Bootstrap design system

**Cons:**

- Requires JavaScript
- Must handle accessibility manually (`aria-invalid`, `aria-describedby`)

> **Accessibility warning:** Bootstrap's custom validation styles and tooltips (`.valid-tooltip` / `.invalid-tooltip`) are **not accessible** to assistive technologies. Validation tooltips rely on CSS positioning and are not announced by screen readers. Always pair visual feedback with `aria-invalid="true"` and `aria-describedby` pointing to a visible `.valid-feedback` / `.invalid-feedback` element to ensure all users receive error information. Add the error id only while the control is invalid: a hidden referenced element is still announced.

## Server-Side Validation

Validates on the server and returns results via AJAX or page reload.

### With AJAX

```html
<form id="serverForm">
  <div class="mb-3">
    <label for="username" class="form-label">Username</label>
    <input type="text" class="form-control" id="username" name="username" data-error-id="usernameError" required>
    <div id="usernameError" class="invalid-feedback">Username already taken.</div>
  </div>
  <button type="submit" class="btn btn-primary">Submit</button>
</form>

<script>
// Reference the error message only while the field is invalid
function setError(field, invalid) {
  const errorId = field.dataset.errorId;
  const ids = (field.getAttribute('aria-describedby') || '').split(' ').filter(id => id && id !== errorId);
  if (invalid && errorId) ids.push(errorId);
  if (ids.length) field.setAttribute('aria-describedby', ids.join(' '));
  else field.removeAttribute('aria-describedby');
  if (invalid) field.setAttribute('aria-invalid', 'true');
  else field.removeAttribute('aria-invalid');
}

const serverForm = document.getElementById('serverForm');
// Bumped on every submit and every edit, so a response for older values is ignored
let latestRequest = 0;

// A server error describes the value that was sent, so clear it as soon as the field changes
serverForm.addEventListener('input', function(event) {
  latestRequest++;
  event.target.classList.remove('is-invalid', 'is-valid');
  setError(event.target, false);
});

serverForm.addEventListener('submit', async function(event) {
  event.preventDefault();
  const form = event.target;
  const formData = new FormData(form);
  const request = ++latestRequest;

  try {
    const response = await fetch('/api/validate', {
      method: 'POST',
      body: formData
    });
    const result = await response.json();
    if (request !== latestRequest) return;

    // Clear previous validation states
    form.querySelectorAll('.is-invalid, .is-valid').forEach(el => {
      el.classList.remove('is-invalid', 'is-valid');
      setError(el, false);
    });

    if (result.errors) {
      // Apply validation errors
      Object.entries(result.errors).forEach(([field, message]) => {
        const input = form.querySelector(`[name="${field}"]`);
        const feedback = input.nextElementSibling;
        input.classList.add('is-invalid');
        setError(input, true);
        if (feedback) feedback.textContent = message;
      });
    } else {
      // Success - submit or redirect
      form.submit();
    }
  } catch (error) {
    console.error('Validation failed:', error);
  }
});
</script>
```

### With Page Reload (PHP example)

```php
<?php
$errors = [];
if ($_SERVER['REQUEST_METHOD'] === 'POST') {
    if (empty($_POST['email'])) {
        $errors['email'] = 'Email is required.';
    }
}
?>

<form method="POST">
  <div class="mb-3">
    <label for="email" class="form-label">Email</label>
    <input type="email"
           class="form-control <?= isset($errors['email']) ? 'is-invalid' : '' ?>"
           id="email"
           name="email"
           value="<?= htmlspecialchars($_POST['email'] ?? '') ?>"
           <?= isset($errors['email']) ? 'aria-invalid="true" aria-describedby="emailError"' : '' ?>>
    <?php if (isset($errors['email'])): ?>
      <div id="emailError" class="invalid-feedback"><?= $errors['email'] ?></div>
    <?php endif; ?>
  </div>
  <button type="submit" class="btn btn-primary">Submit</button>
</form>
```

**Pros:**

- Validates business logic (uniqueness, authorization)
- Cannot be bypassed by users
- Required for security-critical validation

**Cons:**

- Slower feedback (network round-trip)
- More complex implementation
- Requires backend integration

## Combining Approaches

Best practice: use client-side validation for immediate feedback, server-side for security.

```html
<form class="needs-validation" novalidate>
  <!-- Client-side: immediate feedback -->
  <input type="email" class="form-control" id="email" required>

  <!-- Server-side: applied after AJAX response -->
  <input type="text" class="form-control" id="username">
</form>
```

1. Client-side catches obvious errors instantly
2. Server-side validates business rules and security
3. Both update the same `.is-valid`/`.is-invalid` classes

## Validation Patterns

### Real-Time Validation (On Input)

```javascript
document.getElementById('email').addEventListener('input', function(event) {
  const input = event.target;
  if (input.checkValidity()) {
    input.classList.remove('is-invalid');
    input.classList.add('is-valid');
    input.removeAttribute('aria-invalid');
  } else {
    input.classList.remove('is-valid');
    input.classList.add('is-invalid');
    input.setAttribute('aria-invalid', 'true');
  }
});
```

### Validate on Blur

```javascript
document.querySelectorAll('.form-control').forEach(function(input) {
  input.addEventListener('blur', function() {
    if (!this.value && !this.required) {
      this.classList.remove('is-valid', 'is-invalid');
      this.removeAttribute('aria-invalid');
      return;
    }
    this.classList.toggle('is-valid', this.checkValidity());
    this.classList.toggle('is-invalid', !this.checkValidity());
    if (this.checkValidity()) this.removeAttribute('aria-invalid');
    else this.setAttribute('aria-invalid', 'true');
  });
});
```

### Clear Validation on Focus

```javascript
document.querySelectorAll('.form-control').forEach(function(input) {
  input.addEventListener('focus', function() {
    this.classList.remove('is-valid', 'is-invalid');
    this.removeAttribute('aria-invalid');
  });
});
```

## Accessibility Requirements

All validation approaches must include:

| Requirement | Implementation |
|-------------|----------------|
| Error announcement | `aria-invalid="true"` on invalid inputs |
| Error description | `aria-describedby` pointing to feedback, only while invalid |
| Focus management | Move focus to first error on submit |
| Color independence | Don't rely solely on red/green colors |

See `accessibility-checklist.md` for complete requirements.
