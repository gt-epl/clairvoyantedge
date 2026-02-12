// ==UserScript==
// @name         CloudlabPrintManifest
// @namespace    http://tampermonkey.net/
// @version      2025-01-23
// @description  try to take over the world!
// @author       You
// @match        https://www.cloudlab.us/status.php?uuid=*
// @icon         https://www.google.com/s2/favicons?sz=64&domain=cloudlab.us
// @grant        GM_download
// @run-at       document-end
// ==/UserScript==

(function() {
    'use strict';

    // Your code here...
    // Function to click the link and grab content from the div
     function clickAndGrabContent() {
        var showTab = document.getElementById('show_listview_tab');
        if (showTab) {
            showTab.click();

            // Wait for a moment to allow content to load after the click (adjust timeout as needed)
            setTimeout(function() {
                // Get the text inside the div with class 'CodeMirror-code' inside 'manifest_textarea'

                const table = document.querySelector('#listview_table');
                if (table) {

                    // Get the header row to use as keys for the objects
                    var headers = [];
                    var headerCells = table.rows[0].cells;
                    for (var i = 0; i < headerCells.length; i++) {
                        var header = headerCells[i].textContent || headerCells[i].innerText
                        headers.push(header.trim().split(' ')[0]);
                    }

                    // Initialize an array to hold the rows as objects
                    var tableData = [];

                    // Loop through each row in the table (skip the header row)
                    for (i = 1; i < table.rows.length; i++) {
                        var row = table.rows[i];
                        var rowData = {};

                        // Loop through each cell in the row and assign data to the object using headers as keys
                        for (var j = 0; j < row.cells.length; j++) {
                            var cellValue = row.cells[j].textContent || row.cells[j].innerText;
                            rowData[headers[j]] = cellValue.trim();
                        }

                        // Push the row object into the tableData array
                        tableData.push(rowData);
                    }

                    // Log the extracted data as an array of objects
                    var formattedText = createSSHConfigText(tableData);
                    console.log(formattedText);
                    createLinkAndDownload(formattedText, 'clab.config');

                    //var formattedText = createInventoryText(tableData);
                    //console.log(formattedText);
                    //createLinkAndDownload(formattedText, 'inventory.ini');
                } else {
                    console.log("Could not find the listview_table");
                }
            }, 1000); // 1000ms delay (adjust if necessary)
        } else {
            console.log("The <a> tag with ID 'show_listview_tab' was not found.");
        }
    }

    function createLinkAndDownload(formattedText, filename) {
        const blob = new Blob([formattedText], { type: 'text/plain' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = filename;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
    }

    //Change the SSHKEY_PATH below to match your sshkeys
function createSSHConfigText(tableData) {
    let SSHKEY_PATH = '~/.ssh/sshkeys/cloudlab'
    let formattedOutput = '';
    tableData.forEach(data => {
       const NAME = data.ID;
       const sshParts = data.SSH.split(' ');

       const portIndex = sshParts.indexOf('-p');
       const port = portIndex !== -1 ? sshParts[portIndex + 1] : '22';

       const userHostPart = portIndex !== -1 ? sshParts[3] : sshParts[1];
       const USER = userHostPart.split('@')[0];
       const HOSTNAME = userHostPart.split('@')[1];

       formattedOutput += `
Host ${NAME}
  User ${USER}
  Hostname ${HOSTNAME}
  Port ${port}
  IdentityFile ${SSHKEY_PATH}
  StrictHostKeyChecking=no
  UserKnownHostsFile ~/.ssh/clab_hosts
  ServerAliveInterval 120
`;
    });
    return formattedOutput;
}

    // create a function to create the ansible inventory.ini file
    function createInventoryText(tableData) {
        let formattedOutput = '[servers]';
        tableData.forEach(data => {
            const NAME = data.ID;
            const sshArgs = data.SSH.split(' ')[1];
            const USER = sshArgs.split('@')[0];
            const HOSTNAME = sshArgs.split('@')[1];
            formattedOutput += `
${NAME} ansible_host=${HOSTNAME} ansible_user=${USER}
`;
        });

        return formattedOutput;
    }


    // Create a button and style it
    function createButton() {
        // Check if the button already exists (to avoid adding it multiple times)
        if (!document.getElementById('tampermonkeyButton')) {
            var button = document.createElement('button');
            button.id = 'tampermonkeyButton';
            button.innerHTML = 'Fetch Nodes!';
            button.style.position = 'fixed';
            button.style.bottom = '40px'; // Adjust position on the screen
            button.style.right = '20px'; // Adjust position on the screen
            button.style.zIndex = '9999'; // Ensure it's on top of other content
            button.style.padding = '10px 20px';
            button.style.fontSize = '16px';
            button.style.backgroundColor = '#4CAF50';
            button.style.color = 'white';
            button.style.border = 'none';
            button.style.borderRadius = '5px';
            button.style.cursor = 'pointer';

            // Add an event listener to the button to trigger the function when clicked
            button.addEventListener('click', function() {
                console.log('Button clicked!');
                clickAndGrabContent();
            });

            // Append the button to the body of the page
            document.body.appendChild(button);
        }
    }

    // Run the function to create the button
    createButton();


})();