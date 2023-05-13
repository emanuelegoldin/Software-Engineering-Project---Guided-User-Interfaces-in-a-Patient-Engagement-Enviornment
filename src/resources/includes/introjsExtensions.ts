import introJs from 'intro.js';

/**
 * This function is used to start the intro.js tour. After starting the tour, an event listener is added to the document
 * to check if the mouse is inside or outside the helper layer div. If the mouse is outside the div, the pointer-events-none
 * class is removed from the overlay element. This is done to make sure that the user can exit out of the tour when clicking
 * outside of the highlighted layer. If the mouse is inside the div, the pointer-events-none class is added to the overlay
 * element. That way, the user can interact with elements within the highlighted areas.
 * @param intro - The intro.js object
 */
function startIntro(intro: introJs) {
    intro.start();

    const specificDiv = document.querySelector('.introjs-helperLayer');
    const overlayElement = document.querySelector('.introjs-overlay');

    // Event listener for mouse movement on the document
    document.addEventListener('mousemove', handleMouseMove);

    // NOTE: This function might not be efficient. Has to be further investigated.
    function handleMouseMove(event) {
        // Get the mouse coordinates
        const mouseX = event.clientX;
        const mouseY = event.clientY;

        // Get the boundaries of the specific div
        const divRect = specificDiv.getBoundingClientRect();
        const divLeft = divRect.left;
        const divTop = divRect.top;
        const divRight = divRect.right;
        const divBottom = divRect.bottom;

        // Check if the mouse coordinates are outside the specific div
        if (
            mouseX < divLeft ||
            mouseX > divRight ||
            mouseY < divTop ||
            mouseY > divBottom
        ) {
            // Mouse is outside the specific div
            overlayElement.classList.remove('pointer-events-none');
        } else {
            // Mouse is inside the specific div
            overlayElement.classList.add('pointer-events-none');
        }
    }
}
