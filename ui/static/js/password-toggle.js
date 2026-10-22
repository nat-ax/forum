for (const button of document.querySelectorAll('.password-toggle')) {
    const input = document.getElementById(button.getAttribute('aria-controls'));
    if (!input) continue;

    button.hidden = false;
    button.addEventListener('click', () => {
        const showPassword = input.type === 'password';
        input.type = showPassword ? 'text' : 'password';
        button.textContent = showPassword ? 'Hide' : 'Show';
        button.setAttribute('aria-label', showPassword ? 'Hide password' : 'Show password');
        button.setAttribute('aria-pressed', String(showPassword));
    });
}
