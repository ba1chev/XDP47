export function makeToast(elId='toast') {
  const el = document.getElementById(elId);
  return function(msg) {
    if(!el) return;
    el.textContent = msg;
    el.classList.add('show');
    setTimeout(()=>{ el.classList.remove('show'); }, 1800);
  };
}
