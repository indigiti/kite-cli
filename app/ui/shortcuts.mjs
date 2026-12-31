// Focused-window shortcuts; all trading actions go through existing UI handlers.
export function shortcutAction(e,{focused=true,visible=true,modal=false,editing=false,enabled=true}={}){
 if(!enabled||!focused||!visible||modal||editing||e.defaultPrevented||e.repeat||e.isComposing||e.altKey||e.metaKey||e.shiftKey&&e.key!=='+' )return null;
 const k=e.key.toLowerCase();
 if(e.ctrlKey)return ({p:'pin',r:'refresh'})[k]??null;
 return ({b:'buy',s:'sell','1':'lot:1','2':'lot:2','5':'lot:5','0':'lot:10','+':'increase','-':'decrease',f2:'price',f3:'lots'})[k]??null;
}
export function installShortcuts(doc=document){
 const get=id=>doc.getElementById(id);
 const enabled=get('shortcutEnabled');
 doc.addEventListener('keydown',e=>{
 const editing=[e.target,doc.activeElement].some(x=>x?.isContentEditable||x?.closest?.('input,textarea,select,[contenteditable=true],[role=textbox]'));
 const a=shortcutAction(e,{focused:doc.hasFocus(),visible:doc.visibilityState==='visible',modal:!!doc.querySelector('dialog[open]'),editing,enabled:enabled.checked});
 if(!a)return;
 const id=a==='price'||a==='lots'?a:null;
 if(id){const el=get(id);if(el&&!el.hidden&&!el.disabled){e.preventDefault();el.focus();el.select();}return;}
 if(a.startsWith('lot:')||a==='increase'||a==='decrease'){
 const el=get('lots'),n=Number(el.value),v=a.startsWith('lot:')?Number(a.slice(4)):n+(a==='increase'?1:-1);
 if(Number.isSafeInteger(v)&&v>0&&!el.disabled){e.preventDefault();el.value=String(v);el.dispatchEvent(new Event('input',{bubbles:true}));}return;}
 const el=get(a);if(el&&!el.disabled&&!el.hidden){e.preventDefault();el.click();}
 });
}
if(typeof document!=='undefined')installShortcuts();
