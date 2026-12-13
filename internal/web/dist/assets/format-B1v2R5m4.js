import{a1 as $,t as k,y as E,d as y,h as w,m as F,aG as O,I as V,i as A,C as B,p as b,ae as D,o as L,c as H,b as x}from"./index-CX9tYCgy.js";import{i as T,p as v}from"./request-DU2aCk7v.js";let S=!1;function j(){if(T&&window.CSS&&!S&&(S=!0,"registerProperty"in(window==null?void 0:window.CSS)))try{CSS.registerProperty({name:"--n-color-start",syntax:"<color>",inherits:!1,initialValue:"#0000"}),CSS.registerProperty({name:"--n-color-end",syntax:"<color>",inherits:!1,initialValue:"#0000"})}catch{}}function G(e){const{heightSmall:t,heightMedium:r,heightLarge:n,borderRadius:o}=e;return{color:"#eee",colorEnd:"#ddd",borderRadius:o,heightSmall:t,heightMedium:r,heightLarge:n}}const I={common:$,self:G},K=k([E("skeleton",`
 height: 1em;
 width: 100%;
 transition:
 --n-color-start .3s var(--n-bezier),
 --n-color-end .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 animation: 2s skeleton-loading infinite cubic-bezier(0.36, 0, 0.64, 1);
 background-color: var(--n-color-start);
 `),k("@keyframes skeleton-loading",`
 0% {
 background: var(--n-color-start);
 }
 40% {
 background: var(--n-color-end);
 }
 80% {
 background: var(--n-color-start);
 }
 100% {
 background: var(--n-color-start);
 }
 `)]),U=Object.assign(Object.assign({},B.props),{text:Boolean,round:Boolean,circle:Boolean,height:[String,Number],width:[String,Number],size:String,repeat:{type:Number,default:1},animated:{type:Boolean,default:!0},sharp:{type:Boolean,default:!0}}),ee=y({name:"Skeleton",inheritAttrs:!1,props:U,setup(e){j();const{mergedClsPrefixRef:t,mergedComponentPropsRef:r}=A(e),n=b(()=>{var i,a;return e.size||((a=(i=r==null?void 0:r.value)===null||i===void 0?void 0:i.Skeleton)===null||a===void 0?void 0:a.size)}),o=B("Skeleton","-skeleton",K,I,e,t);return{mergedClsPrefix:t,style:b(()=>{var i,a;const f=o.value,{common:{cubicBezierEaseInOut:M}}=f,m=f.self,{color:z,colorEnd:_,borderRadius:C}=m;let l;const{circle:c,sharp:P,round:R,width:s,height:u,text:g,animated:N}=e,p=n.value;p!==void 0&&(l=m[D("height",p)]);const d=c?(i=s??u)!==null&&i!==void 0?i:l:s,h=(a=c?s??u:u)!==null&&a!==void 0?a:l;return{display:g?"inline-block":"",verticalAlign:g?"-0.125em":"",borderRadius:c?"50%":R?"4096px":P?"":C,width:typeof d=="number"?v(d):d,height:typeof h=="number"?v(h):h,animation:N?"":"none","--n-bezier":M,"--n-color-start":z,"--n-color-end":_}})}},render(){const{repeat:e,style:t,mergedClsPrefix:r,$attrs:n}=this,o=w("div",F({class:`${r}-skeleton`,style:t},n));return e>1?w(V,null,O(e,null).map(i=>[o,`
`])):o}}),W={xmlns:"http://www.w3.org/2000/svg","xmlns:xlink":"http://www.w3.org/1999/xlink",viewBox:"0 0 512 512"},q=x("path",{d:"M221.09 64a157.09 157.09 0 1 0 157.09 157.09A157.1 157.1 0 0 0 221.09 64z",fill:"none",stroke:"currentColor","stroke-miterlimit":"10","stroke-width":"32"},null,-1),J=x("path",{fill:"none",stroke:"currentColor","stroke-linecap":"round","stroke-miterlimit":"10","stroke-width":"32",d:"M338.29 338.29L448 448"},null,-1),Q=[q,J],te=y({name:"SearchOutline",render:function(t,r){return L(),H("svg",W,Q)}});function re(e){if(!Number.isFinite(e)||e<0)return"—";if(e===0)return"0 B";const t=1024,r=["B","KB","MB","GB","TB","PB","EB"],n=Math.max(0,Math.min(r.length-1,Math.floor(Math.log(e)/Math.log(t))));return parseFloat((e/Math.pow(t,n)).toFixed(2))+" "+r[n]}function ne(e){if(!Number.isFinite(e)||e<0)return"—";if(e<60)return`${Math.floor(e)}秒`;const t=Math.floor(e/86400),r=Math.floor(e%86400/3600),n=Math.floor(e%3600/60);return t>0?`${t}天 ${r}小时`:r>0?`${r}小时 ${n}分钟`:`${n}分钟`}function X(e){return e>0&&e<1e10?e*1e3:e}function oe(e){if(!e)return"永久";const t=new Date(X(e));return t<new Date?"已过期":t.toLocaleDateString("zh-CN")}function ie(e=16){const t="ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789";let r="";const n=Math.floor(256/t.length)*t.length;for(;r.length<e;)for(const o of crypto.getRandomValues(new Uint8Array(32)))if(o<n&&(r+=t[o%t.length]),r.length===e)break;return r}export{ee as N,te as S,ne as a,oe as b,X as e,re as f,ie as g};
