export const debounce = (fn, timeout) => {
  if (timeout) clearTimeout(timeout);

  timeout = setTimeout(() => {
    fn();
  }, 250); // delay by 250ms
};
