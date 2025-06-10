export const handleMultiSelect = (event, row, tabulator, lastPosition) => {
  const position = row.getPosition();

  // Manage the click event and Tabulator row selection
  if (event.shiftKey && lastPosition) {
    // Shift + Click - selects a range of rows
    let start = Math.min(position, lastPosition);
    let end = Math.max(position, lastPosition);
    const rowsToSelect = [];

    for (let i = start; i <= end; i++) {
      const currRow = tabulator.getRowFromPosition(i);
      rowsToSelect.push(currRow);
    }
    tabulator.selectRow(rowsToSelect);

    // Prevents text selection that happens with Shift + Click
    document.getSelection().removeAllRanges();
  } else if (event.ctrlKey || event.metaKey) {
    // Supports Cmd key on MacOS
    // Ctrl + Click - toggles additional rows
    if (tabulator.getSelectedRows().includes(row)) {
      tabulator.deselectRow(row);
    } else {
      tabulator.selectRow(row);
    }
  } else if (!event.ctrlKey && !event.metaKey) {
    // Regular Click - resets the selection to one row
    tabulator.deselectRow(); // De-select all rows
    tabulator.selectRow(row);
  }
};
