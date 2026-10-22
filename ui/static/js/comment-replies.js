for (const button of document.querySelectorAll('.reply-toggle:not(:disabled)')) {
    const composer = document.getElementById(button.getAttribute('aria-controls'));
    if (!composer) continue;

    function closeComposer() {
        composer.hidden = true;
        button.setAttribute('aria-expanded', 'false');
        button.focus();
    }

    button.addEventListener('click', () => {
        if (!composer.hidden) {
            closeComposer();
            return;
        }
        composer.hidden = false;
        button.setAttribute('aria-expanded', 'true');
        composer.querySelector('textarea').focus();
    });

    composer.querySelector('.reply-cancel').addEventListener('click', closeComposer);
    composer.addEventListener('keydown', event => {
        if (event.key === 'Escape') {
            event.preventDefault();
            closeComposer();
        }
    });
}
