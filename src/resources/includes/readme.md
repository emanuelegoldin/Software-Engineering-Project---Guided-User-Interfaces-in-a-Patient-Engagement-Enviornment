# Resources

## Intro.js

To get started with using intro.js on the ITH website, you will need to include the intro.js library in your project. You can find the library here: https://introjs.com/. At the time of writing, the latest version is 7.0.1. 
**_After_** including the library, you will need to include the CSS and JS files from the src/resources/intro-js directory.
Both files are required to make interacting with highlighted areas on the ITH website possible. It has been tested with intro.js version 7.0.1.
The `/intro-js/introjsCustomCss.css` file further contains some example styling and animation disable for intro.js hints.
The `/intro-js/introjsExtensions.js` file contains a function that can be called with an `introJs()` object. An example of this is shown in `/intro-js/introjs-demo.html`
The additional CSS is based on a GitHub issue from the intro.js project. The issue is located here: https://github.com/usablica/intro.js/issues/418.

**_Make sure to include the js file after the intro.js file and the CSS file after the introjs.css file._**
**_The last included JS code should be the guidance code!_**

## Note on multiple workflows on the same page

The application will generate the same function (showIntro()) for each created workflow on a page. These functions have to be renamed to be unique if multiple workflows are added to the same page. 