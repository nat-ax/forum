const dropdowns = [...document.querySelectorAll('.filter-dropdown')];

function closeDropdown(dropdown, restoreFocus = false) {
    dropdown.querySelector('.filter-trigger').setAttribute('aria-expanded', 'false');
    dropdown.querySelector('.filter-options').hidden = true;
    if (restoreFocus) dropdown.querySelector('.filter-trigger').focus();
}

for (const dropdown of dropdowns) {
    const trigger = dropdown.querySelector('.filter-trigger');
    const menu = dropdown.querySelector('.filter-options');
    const options = [...menu.querySelectorAll('[role="option"]')];
    const enabledOptions = options.filter(option => !option.disabled);

    function openDropdown() {
        dropdowns.filter(other => other !== dropdown).forEach(other => closeDropdown(other));
        trigger.setAttribute('aria-expanded', 'true');
        menu.hidden = false;
    }

    trigger.addEventListener('click', () => {
        if (menu.hidden) {
            openDropdown();
        } else {
            closeDropdown(dropdown);
        }
    });

    for (const option of options) {
        option.addEventListener('click', () => {
            if (option.disabled) return;
            options.forEach(other => other.setAttribute('aria-selected', String(other === option)));
            dropdown.querySelector('input').value = option.dataset.value;
            trigger.querySelector('span').textContent = option.textContent;
            closeDropdown(dropdown, true);
        });
    }

    dropdown.addEventListener('keydown', event => {
        if (event.key === 'Escape') {
            closeDropdown(dropdown, true);
            return;
        }
        if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return;
        event.preventDefault();
        const wasClosed = menu.hidden;
        openDropdown();
        let index = enabledOptions.indexOf(document.activeElement);
        if (wasClosed) {
            const selected = enabledOptions.findIndex(option => option.getAttribute('aria-selected') === 'true');
            index = selected < 0 ? 0 : selected;
        } else if (event.key === 'ArrowDown') {
            index = (index + 1) % enabledOptions.length;
        } else if (event.key === 'ArrowUp') {
            index = (index - 1 + enabledOptions.length) % enabledOptions.length;
        }
        if (event.key === 'Home') index = 0;
        if (event.key === 'End') index = enabledOptions.length - 1;
        enabledOptions[index].focus();
    });

    dropdown.addEventListener('focusout', event => {
        if (!dropdown.contains(event.relatedTarget)) closeDropdown(dropdown);
    });
}

document.addEventListener('click', event => {
    dropdowns.filter(dropdown => !dropdown.contains(event.target)).forEach(dropdown => closeDropdown(dropdown));
});
