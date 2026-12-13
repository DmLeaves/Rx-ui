import{d as Z,h as d,r as z,aK as Ft,aL as It,aM as ve,aN as Ot,X as Mt,a7 as Dt,q as Je,m as Ht,I as Ut,a3 as Vt,aO as Xt,aP as qt,p as le,aQ as Gt,y as l,z as b,t as P,A as F,a2 as Kt,i as Yt,C as Qe,l as we,U as Ze,k as Jt,D as Qt,aR as Zt,g as ea,aS as ta,_ as aa,an as Ce,ae as U,v as ra,s as na,F as V,o as ie,c as Ae,b as ee,a as u,w as x,u as s,M as ke,K as Re,f as Y,L as de,aT as oa}from"./index-CX9tYCgy.js";import{c as Q}from"./certificate-C_0b9yFK.js";import{j as Ie,V as Se,u as la,m as ia,n as fe,c as be,B as X}from"./request-DU2aCk7v.js";import{R as sa}from"./RefreshOutline-CEvQp354.js";import{A as da,T as ca}from"./TrashOutline-CRH2NHdh.js";import{A as ua}from"./Add-BKnhkR7b.js";import{j as fa,k as Oe,f as Te,o as ba,l as Me}from"./Popover-CVuMH4AK.js";import{C as pa}from"./CreateOutline-C_ir0V0I.js";import{u as va,N as q}from"./use-message-CuSazcE-.js";import{N as pe}from"./Space-BsyKCRXI.js";import{N as ze}from"./Alert-CmItexu5.js";import{N as ga}from"./DataTable-_vSRNE18.js";import{N as ha}from"./Modal-By7dA0Qq.js";import{N as oe}from"./Icon-CZ4DkvMh.js";import{a as De,b as M}from"./FormItem-CuF43HmS.js";import{N as He}from"./Switch-2gKAGC7U.js";import{b as Ue}from"./Select-xDPnXgfM.js";import{N as ma}from"./Popconfirm-CskZsSUY.js";import"./Tooltip-DUkr_e-V.js";import"./use-lock-html-scroll-bQtFYXHs.js";const xa=Oe(".v-x-scroll",{overflow:"auto",scrollbarWidth:"none"},[Oe("&::-webkit-scrollbar",{width:0,height:0})]),ya=Z({name:"XScroll",props:{disabled:Boolean,onScroll:Function},setup(){const e=z(null);function r(p){!(p.currentTarget.offsetWidth<p.currentTarget.scrollWidth)||p.deltaY===0||(p.currentTarget.scrollLeft+=p.deltaY+p.deltaX,p.preventDefault())}const f=Ft();return xa.mount({id:"vueuc/x-scroll",head:!0,anchorMetaName:fa,ssr:f}),Object.assign({selfRef:e,handleWheel:r},{scrollTo(...p){var S;(S=e.value)===null||S===void 0||S.scrollTo(...p)}})},render(){return d("div",{ref:"selfRef",onScroll:this.onScroll,onWheel:this.disabled?void 0:this.handleWheel,class:"v-x-scroll"},this.$slots)}});var wa=/\s/;function Ca(e){for(var r=e.length;r--&&wa.test(e.charAt(r)););return r}var ka=/^\s+/;function Ra(e){return e&&e.slice(0,Ca(e)+1).replace(ka,"")}var Ve=NaN,Sa=/^[-+]0x[0-9a-f]+$/i,Ta=/^0b[01]+$/i,za=/^0o[0-7]+$/i,$a=parseInt;function Xe(e){if(typeof e=="number")return e;if(It(e))return Ve;if(ve(e)){var r=typeof e.valueOf=="function"?e.valueOf():e;e=ve(r)?r+"":r}if(typeof e!="string")return e===0?e:+e;e=Ra(e);var f=Ta.test(e);return f||za.test(e)?$a(e.slice(2),f?2:8):Sa.test(e)?Ve:+e}var $e=function(){return Ot.Date.now()},Pa="Expected a function",_a=Math.max,Ea=Math.min;function Aa(e,r,f){var C,p,S,k,h,y,R=0,T=!1,c=!1,B=!0;if(typeof e!="function")throw new TypeError(Pa);r=Xe(r)||0,ve(f)&&(T=!!f.leading,c="maxWait"in f,S=c?_a(Xe(f.maxWait)||0,r):S,B="trailing"in f?!!f.trailing:B);function _(v){var N=C,G=p;return C=p=void 0,R=v,k=e.apply(G,N),k}function $(v){return R=v,h=setTimeout(j,r),T?_(v):k}function E(v){var N=v-y,G=v-R,K=r-N;return c?Ea(K,S-G):K}function L(v){var N=v-y,G=v-R;return y===void 0||N>=r||N<0||c&&G>=S}function j(){var v=$e();if(L(v))return W(v);h=setTimeout(j,E(v))}function W(v){return h=void 0,B&&C?_(v):(C=p=void 0,k)}function I(){h!==void 0&&clearTimeout(h),R=0,C=y=p=h=void 0}function O(){return h===void 0?k:W($e())}function w(){var v=$e(),N=L(v);if(C=arguments,p=this,y=v,N){if(h===void 0)return $(y);if(c)return clearTimeout(h),h=setTimeout(j,r),_(y)}return h===void 0&&(h=setTimeout(j,r)),k}return w.cancel=I,w.flush=O,w}var Wa="Expected a function";function Ba(e,r,f){var C=!0,p=!0;if(typeof e!="function")throw new TypeError(Wa);return ve(f)&&(C="leading"in f?!!f.leading:C,p="trailing"in f?!!f.trailing:p),Aa(e,r,{leading:C,maxWait:r,trailing:p})}const We=Mt("n-tabs"),et={tab:[String,Number,Object,Function],name:{type:[String,Number],required:!0},disabled:Boolean,displayDirective:{type:String,default:"if"},closable:{type:Boolean,default:void 0},tabProps:Object,label:[String,Number,Object,Function]},qe=Z({__TAB_PANE__:!0,name:"TabPane",alias:["TabPanel"],props:et,slots:Object,setup(e){const r=Je(We,null);return r||Dt("tab-pane","`n-tab-pane` must be placed inside `n-tabs`."),{style:r.paneStyleRef,class:r.paneClassRef,mergedClsPrefix:r.mergedClsPrefixRef}},render(){return d("div",{class:[`${this.mergedClsPrefix}-tab-pane`,this.class],style:this.style},this.$slots)}}),La=Object.assign({internalLeftPadded:Boolean,internalAddable:Boolean,internalCreatedByPane:Boolean},Gt(et,["displayDirective"])),Ee=Z({__TAB__:!0,inheritAttrs:!1,name:"Tab",props:La,setup(e){const{mergedClsPrefixRef:r,valueRef:f,typeRef:C,closableRef:p,tabStyleRef:S,addTabStyleRef:k,tabClassRef:h,addTabClassRef:y,tabChangeIdRef:R,onBeforeLeaveRef:T,triggerRef:c,handleAdd:B,activateTab:_,handleClose:$}=Je(We);return{trigger:c,mergedClosable:le(()=>{if(e.internalAddable)return!1;const{closable:E}=e;return E===void 0?p.value:E}),style:S,addStyle:k,tabClass:h,addTabClass:y,clsPrefix:r,value:f,type:C,handleClose(E){E.stopPropagation(),!e.disabled&&$(e.name)},activateTab(){if(e.disabled)return;if(e.internalAddable){B();return}const{name:E}=e,L=++R.id;if(E!==f.value){const{value:j}=T;j?Promise.resolve(j(e.name,f.value)).then(W=>{W&&R.id===L&&_(E)}):_(E)}}}},render(){const{internalAddable:e,clsPrefix:r,name:f,disabled:C,label:p,tab:S,value:k,mergedClosable:h,trigger:y,$slots:{default:R}}=this,T=p??S;return d("div",{class:`${r}-tabs-tab-wrapper`},this.internalLeftPadded?d("div",{class:`${r}-tabs-tab-pad`}):null,d("div",Object.assign({key:f,"data-name":f,"data-disabled":C?!0:void 0},Ht({class:[`${r}-tabs-tab`,k===f&&`${r}-tabs-tab--active`,C&&`${r}-tabs-tab--disabled`,h&&`${r}-tabs-tab--closable`,e&&`${r}-tabs-tab--addable`,e?this.addTabClass:this.tabClass],onClick:y==="click"?this.activateTab:void 0,onMouseenter:y==="hover"?this.activateTab:void 0,style:e?this.addStyle:this.style},this.internalCreatedByPane?this.tabProps||{}:this.$attrs)),d("span",{class:`${r}-tabs-tab__label`},e?d(Ut,null,d("div",{class:`${r}-tabs-tab__height-placeholder`}," "),d(Vt,{clsPrefix:r},{default:()=>d(ua,null)})):R?R():typeof T=="object"?T:Xt(T??f)),h&&this.type==="card"?d(qt,{clsPrefix:r,class:`${r}-tabs-tab__close`,onClick:this.handleClose,disabled:C}):null))}}),ja=l("tabs",`
 box-sizing: border-box;
 width: 100%;
 display: flex;
 flex-direction: column;
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
`,[b("segment-type",[l("tabs-rail",[P("&.transition-disabled",[l("tabs-capsule",`
 transition: none;
 `)])])]),b("top",[l("tab-pane",`
 padding: var(--n-pane-padding-top) var(--n-pane-padding-right) var(--n-pane-padding-bottom) var(--n-pane-padding-left);
 `)]),b("left",[l("tab-pane",`
 padding: var(--n-pane-padding-right) var(--n-pane-padding-bottom) var(--n-pane-padding-left) var(--n-pane-padding-top);
 `)]),b("left, right",`
 flex-direction: row;
 `,[l("tabs-bar",`
 width: 2px;
 right: 0;
 transition:
 top .2s var(--n-bezier),
 max-height .2s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `),l("tabs-tab",`
 padding: var(--n-tab-padding-vertical); 
 `)]),b("right",`
 flex-direction: row-reverse;
 `,[l("tab-pane",`
 padding: var(--n-pane-padding-left) var(--n-pane-padding-top) var(--n-pane-padding-right) var(--n-pane-padding-bottom);
 `),l("tabs-bar",`
 left: 0;
 `)]),b("bottom",`
 flex-direction: column-reverse;
 justify-content: flex-end;
 `,[l("tab-pane",`
 padding: var(--n-pane-padding-bottom) var(--n-pane-padding-right) var(--n-pane-padding-top) var(--n-pane-padding-left);
 `),l("tabs-bar",`
 top: 0;
 `)]),l("tabs-rail",`
 position: relative;
 padding: 3px;
 border-radius: var(--n-tab-border-radius);
 width: 100%;
 background-color: var(--n-color-segment);
 transition: background-color .3s var(--n-bezier);
 display: flex;
 align-items: center;
 `,[l("tabs-capsule",`
 border-radius: var(--n-tab-border-radius);
 position: absolute;
 pointer-events: none;
 background-color: var(--n-tab-color-segment);
 box-shadow: 0 1px 3px 0 rgba(0, 0, 0, .08);
 transition: transform 0.3s var(--n-bezier);
 `),l("tabs-tab-wrapper",`
 flex-basis: 0;
 flex-grow: 1;
 display: flex;
 align-items: center;
 justify-content: center;
 `,[l("tabs-tab",`
 overflow: hidden;
 border-radius: var(--n-tab-border-radius);
 width: 100%;
 display: flex;
 align-items: center;
 justify-content: center;
 `,[b("active",`
 font-weight: var(--n-font-weight-strong);
 color: var(--n-tab-text-color-active);
 `),P("&:hover",`
 color: var(--n-tab-text-color-hover);
 `)])])]),b("flex",[l("tabs-nav",`
 width: 100%;
 position: relative;
 `,[l("tabs-wrapper",`
 width: 100%;
 `,[l("tabs-tab",`
 margin-right: 0;
 `)])])]),l("tabs-nav",`
 box-sizing: border-box;
 line-height: 1.5;
 display: flex;
 transition: border-color .3s var(--n-bezier);
 `,[F("prefix, suffix",`
 display: flex;
 align-items: center;
 `),F("prefix","padding-right: 16px;"),F("suffix","padding-left: 16px;")]),b("top, bottom",[P(">",[l("tabs-nav",[l("tabs-nav-scroll-wrapper",[P("&::before",`
 top: 0;
 bottom: 0;
 left: 0;
 width: 20px;
 `),P("&::after",`
 top: 0;
 bottom: 0;
 right: 0;
 width: 20px;
 `),b("shadow-start",[P("&::before",`
 box-shadow: inset 10px 0 8px -8px rgba(0, 0, 0, .12);
 `)]),b("shadow-end",[P("&::after",`
 box-shadow: inset -10px 0 8px -8px rgba(0, 0, 0, .12);
 `)])])])])]),b("left, right",[l("tabs-nav-scroll-content",`
 flex-direction: column;
 `),P(">",[l("tabs-nav",[l("tabs-nav-scroll-wrapper",[P("&::before",`
 top: 0;
 left: 0;
 right: 0;
 height: 20px;
 `),P("&::after",`
 bottom: 0;
 left: 0;
 right: 0;
 height: 20px;
 `),b("shadow-start",[P("&::before",`
 box-shadow: inset 0 10px 8px -8px rgba(0, 0, 0, .12);
 `)]),b("shadow-end",[P("&::after",`
 box-shadow: inset 0 -10px 8px -8px rgba(0, 0, 0, .12);
 `)])])])])]),l("tabs-nav-scroll-wrapper",`
 flex: 1;
 position: relative;
 overflow: hidden;
 `,[l("tabs-nav-y-scroll",`
 height: 100%;
 width: 100%;
 overflow-y: auto; 
 scrollbar-width: none;
 `,[P("&::-webkit-scrollbar, &::-webkit-scrollbar-track-piece, &::-webkit-scrollbar-thumb",`
 width: 0;
 height: 0;
 display: none;
 `)]),P("&::before, &::after",`
 transition: box-shadow .3s var(--n-bezier);
 pointer-events: none;
 content: "";
 position: absolute;
 z-index: 1;
 `)]),l("tabs-nav-scroll-content",`
 display: flex;
 position: relative;
 min-width: 100%;
 min-height: 100%;
 width: fit-content;
 box-sizing: border-box;
 `),l("tabs-wrapper",`
 display: inline-flex;
 flex-wrap: nowrap;
 position: relative;
 `),l("tabs-tab-wrapper",`
 display: flex;
 flex-wrap: nowrap;
 flex-shrink: 0;
 flex-grow: 0;
 `),l("tabs-tab",`
 cursor: pointer;
 white-space: nowrap;
 flex-wrap: nowrap;
 display: inline-flex;
 align-items: center;
 color: var(--n-tab-text-color);
 font-size: var(--n-tab-font-size);
 background-clip: padding-box;
 padding: var(--n-tab-padding);
 transition:
 box-shadow .3s var(--n-bezier),
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[b("disabled",{cursor:"not-allowed"}),F("close",`
 margin-left: 6px;
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 `),F("label",`
 display: flex;
 align-items: center;
 z-index: 1;
 `)]),l("tabs-bar",`
 position: absolute;
 bottom: 0;
 height: 2px;
 border-radius: 1px;
 background-color: var(--n-bar-color);
 transition:
 left .2s var(--n-bezier),
 max-width .2s var(--n-bezier),
 opacity .3s var(--n-bezier),
 background-color .3s var(--n-bezier);
 `,[P("&.transition-disabled",`
 transition: none;
 `),b("disabled",`
 background-color: var(--n-tab-text-color-disabled)
 `)]),l("tabs-pane-wrapper",`
 position: relative;
 overflow: hidden;
 transition: max-height .2s var(--n-bezier);
 `),l("tab-pane",`
 color: var(--n-pane-text-color);
 width: 100%;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 opacity .2s var(--n-bezier);
 left: 0;
 right: 0;
 top: 0;
 `,[P("&.next-transition-leave-active, &.prev-transition-leave-active, &.next-transition-enter-active, &.prev-transition-enter-active",`
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 transform .2s var(--n-bezier),
 opacity .2s var(--n-bezier);
 `),P("&.next-transition-leave-active, &.prev-transition-leave-active",`
 position: absolute;
 `),P("&.next-transition-enter-from, &.prev-transition-leave-to",`
 transform: translateX(32px);
 opacity: 0;
 `),P("&.next-transition-leave-to, &.prev-transition-enter-from",`
 transform: translateX(-32px);
 opacity: 0;
 `),P("&.next-transition-leave-from, &.next-transition-enter-to, &.prev-transition-leave-from, &.prev-transition-enter-to",`
 transform: translateX(0);
 opacity: 1;
 `)]),l("tabs-tab-pad",`
 box-sizing: border-box;
 width: var(--n-tab-gap);
 flex-grow: 0;
 flex-shrink: 0;
 `),b("line-type, bar-type",[l("tabs-tab",`
 font-weight: var(--n-tab-font-weight);
 box-sizing: border-box;
 vertical-align: bottom;
 `,[P("&:hover",{color:"var(--n-tab-text-color-hover)"}),b("active",`
 color: var(--n-tab-text-color-active);
 font-weight: var(--n-tab-font-weight-active);
 `),b("disabled",{color:"var(--n-tab-text-color-disabled)"})])]),l("tabs-nav",[b("line-type",[b("top",[F("prefix, suffix",`
 border-bottom: 1px solid var(--n-tab-border-color);
 `),l("tabs-nav-scroll-content",`
 border-bottom: 1px solid var(--n-tab-border-color);
 `),l("tabs-bar",`
 bottom: -1px;
 `)]),b("left",[F("prefix, suffix",`
 border-right: 1px solid var(--n-tab-border-color);
 `),l("tabs-nav-scroll-content",`
 border-right: 1px solid var(--n-tab-border-color);
 `),l("tabs-bar",`
 right: -1px;
 `)]),b("right",[F("prefix, suffix",`
 border-left: 1px solid var(--n-tab-border-color);
 `),l("tabs-nav-scroll-content",`
 border-left: 1px solid var(--n-tab-border-color);
 `),l("tabs-bar",`
 left: -1px;
 `)]),b("bottom",[F("prefix, suffix",`
 border-top: 1px solid var(--n-tab-border-color);
 `),l("tabs-nav-scroll-content",`
 border-top: 1px solid var(--n-tab-border-color);
 `),l("tabs-bar",`
 top: -1px;
 `)]),F("prefix, suffix",`
 transition: border-color .3s var(--n-bezier);
 `),l("tabs-nav-scroll-content",`
 transition: border-color .3s var(--n-bezier);
 `),l("tabs-bar",`
 border-radius: 0;
 `)]),b("card-type",[F("prefix, suffix",`
 transition: border-color .3s var(--n-bezier);
 `),l("tabs-pad",`
 flex-grow: 1;
 transition: border-color .3s var(--n-bezier);
 `),l("tabs-tab-pad",`
 transition: border-color .3s var(--n-bezier);
 `),l("tabs-tab",`
 font-weight: var(--n-tab-font-weight);
 border: 1px solid var(--n-tab-border-color);
 background-color: var(--n-tab-color);
 box-sizing: border-box;
 position: relative;
 vertical-align: bottom;
 display: flex;
 justify-content: space-between;
 font-size: var(--n-tab-font-size);
 color: var(--n-tab-text-color);
 `,[b("addable",`
 padding-left: 8px;
 padding-right: 8px;
 font-size: 16px;
 justify-content: center;
 `,[F("height-placeholder",`
 width: 0;
 font-size: var(--n-tab-font-size);
 `),Kt("disabled",[P("&:hover",`
 color: var(--n-tab-text-color-hover);
 `)])]),b("closable","padding-right: 8px;"),b("active",`
 background-color: #0000;
 font-weight: var(--n-tab-font-weight-active);
 color: var(--n-tab-text-color-active);
 `),b("disabled","color: var(--n-tab-text-color-disabled);")])]),b("left, right",`
 flex-direction: column; 
 `,[F("prefix, suffix",`
 padding: var(--n-tab-padding-vertical);
 `),l("tabs-wrapper",`
 flex-direction: column;
 `),l("tabs-tab-wrapper",`
 flex-direction: column;
 `,[l("tabs-tab-pad",`
 height: var(--n-tab-gap-vertical);
 width: 100%;
 `)])]),b("top",[b("card-type",[l("tabs-scroll-padding","border-bottom: 1px solid var(--n-tab-border-color);"),F("prefix, suffix",`
 border-bottom: 1px solid var(--n-tab-border-color);
 `),l("tabs-tab",`
 border-top-left-radius: var(--n-tab-border-radius);
 border-top-right-radius: var(--n-tab-border-radius);
 `,[b("active",`
 border-bottom: 1px solid #0000;
 `)]),l("tabs-tab-pad",`
 border-bottom: 1px solid var(--n-tab-border-color);
 `),l("tabs-pad",`
 border-bottom: 1px solid var(--n-tab-border-color);
 `)])]),b("left",[b("card-type",[l("tabs-scroll-padding","border-right: 1px solid var(--n-tab-border-color);"),F("prefix, suffix",`
 border-right: 1px solid var(--n-tab-border-color);
 `),l("tabs-tab",`
 border-top-left-radius: var(--n-tab-border-radius);
 border-bottom-left-radius: var(--n-tab-border-radius);
 `,[b("active",`
 border-right: 1px solid #0000;
 `)]),l("tabs-tab-pad",`
 border-right: 1px solid var(--n-tab-border-color);
 `),l("tabs-pad",`
 border-right: 1px solid var(--n-tab-border-color);
 `)])]),b("right",[b("card-type",[l("tabs-scroll-padding","border-left: 1px solid var(--n-tab-border-color);"),F("prefix, suffix",`
 border-left: 1px solid var(--n-tab-border-color);
 `),l("tabs-tab",`
 border-top-right-radius: var(--n-tab-border-radius);
 border-bottom-right-radius: var(--n-tab-border-radius);
 `,[b("active",`
 border-left: 1px solid #0000;
 `)]),l("tabs-tab-pad",`
 border-left: 1px solid var(--n-tab-border-color);
 `),l("tabs-pad",`
 border-left: 1px solid var(--n-tab-border-color);
 `)])]),b("bottom",[b("card-type",[l("tabs-scroll-padding","border-top: 1px solid var(--n-tab-border-color);"),F("prefix, suffix",`
 border-top: 1px solid var(--n-tab-border-color);
 `),l("tabs-tab",`
 border-bottom-left-radius: var(--n-tab-border-radius);
 border-bottom-right-radius: var(--n-tab-border-radius);
 `,[b("active",`
 border-top: 1px solid #0000;
 `)]),l("tabs-tab-pad",`
 border-top: 1px solid var(--n-tab-border-color);
 `),l("tabs-pad",`
 border-top: 1px solid var(--n-tab-border-color);
 `)])])])]),Pe=Ba,Na=Object.assign(Object.assign({},Qe.props),{value:[String,Number],defaultValue:[String,Number],trigger:{type:String,default:"click"},type:{type:String,default:"bar"},closable:Boolean,justifyContent:String,size:String,placement:{type:String,default:"top"},tabStyle:[String,Object],tabClass:String,addTabStyle:[String,Object],addTabClass:String,barWidth:Number,paneClass:String,paneStyle:[String,Object],paneWrapperClass:String,paneWrapperStyle:[String,Object],addable:[Boolean,Object],tabsPadding:{type:Number,default:0},animated:Boolean,onBeforeLeave:Function,onAdd:Function,"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],onClose:[Function,Array],labelSize:String,activeName:[String,Number],onActiveNameChange:[Function,Array]}),Fa=Z({name:"Tabs",props:Na,slots:Object,setup(e,{slots:r}){var f,C,p,S;const{mergedClsPrefixRef:k,inlineThemeDisabled:h,mergedComponentPropsRef:y}=Yt(e),R=Qe("Tabs","-tabs",ja,Zt,e,k),T=z(null),c=z(null),B=z(null),_=z(null),$=z(null),E=z(null),L=z(!0),j=z(!0),W=Me(e,["labelSize","size"]),I=le(()=>{var t,a;if(W.value)return W.value;const i=(a=(t=y==null?void 0:y.value)===null||t===void 0?void 0:t.Tabs)===null||a===void 0?void 0:a.size;return i||"medium"}),O=Me(e,["activeName","value"]),w=z((C=(f=O.value)!==null&&f!==void 0?f:e.defaultValue)!==null&&C!==void 0?C:r.default?(S=(p=Te(r.default())[0])===null||p===void 0?void 0:p.props)===null||S===void 0?void 0:S.name:null),v=la(O,w),N={id:0},G=le(()=>{if(!(!e.justifyContent||e.type==="card"))return{display:"flex",justifyContent:e.justifyContent}});we(v,()=>{N.id=0,n(),m()});function K(){var t;const{value:a}=v;return a===null?null:(t=T.value)===null||t===void 0?void 0:t.querySelector(`[data-name="${a}"]`)}function ge(t){if(e.type==="card")return;const{value:a}=c;if(!a)return;const i=a.style.opacity==="0";if(t){const g=`${k.value}-tabs-bar--disabled`,{barWidth:A,placement:D}=e;if(t.dataset.disabled==="true"?a.classList.add(g):a.classList.remove(g),["top","bottom"].includes(D)){if(o(["top","maxHeight","height"]),typeof A=="number"&&t.offsetWidth>=A){const H=Math.floor((t.offsetWidth-A)/2)+t.offsetLeft;a.style.left=`${H}px`,a.style.maxWidth=`${A}px`}else a.style.left=`${t.offsetLeft}px`,a.style.maxWidth=`${t.offsetWidth}px`;a.style.width="8192px",i&&(a.style.transition="none"),a.offsetWidth,i&&(a.style.transition="",a.style.opacity="1")}else{if(o(["left","maxWidth","width"]),typeof A=="number"&&t.offsetHeight>=A){const H=Math.floor((t.offsetHeight-A)/2)+t.offsetTop;a.style.top=`${H}px`,a.style.maxHeight=`${A}px`}else a.style.top=`${t.offsetTop}px`,a.style.maxHeight=`${t.offsetHeight}px`;a.style.height="8192px",i&&(a.style.transition="none"),a.offsetHeight,i&&(a.style.transition="",a.style.opacity="1")}}}function he(){if(e.type==="card")return;const{value:t}=c;t&&(t.style.opacity="0")}function o(t){const{value:a}=c;if(a)for(const i of t)a.style[i]=""}function n(){if(e.type==="card")return;const t=K();t?ge(t):he()}function m(){var t;const a=(t=$.value)===null||t===void 0?void 0:t.$el;if(!a)return;const i=K();if(!i)return;const{scrollLeft:g,offsetWidth:A}=a,{offsetLeft:D,offsetWidth:H}=i;g>D?a.scrollTo({top:0,left:D,behavior:"smooth"}):D+H>g+A&&a.scrollTo({top:0,left:D+H-A,behavior:"smooth"})}const ce=z(null);let me=0,J=null;function tt(t){const a=ce.value;if(a){me=t.getBoundingClientRect().height;const i=`${me}px`,g=()=>{a.style.height=i,a.style.maxHeight=i};J?(g(),J(),J=null):J=g}}function at(t){const a=ce.value;if(a){const i=t.getBoundingClientRect().height,g=()=>{document.body.offsetHeight,a.style.maxHeight=`${i}px`,a.style.height=`${Math.max(me,i)}px`};J?(J(),J=null,g()):J=g}}function rt(){const t=ce.value;if(t){t.style.maxHeight="",t.style.height="";const{paneWrapperStyle:a}=e;if(typeof a=="string")t.style.cssText=a;else if(a){const{maxHeight:i,height:g}=a;i!==void 0&&(t.style.maxHeight=i),g!==void 0&&(t.style.height=g)}}}const Be={value:[]},Le=z("next");function nt(t){const a=v.value;let i="next";for(const g of Be.value){if(g===a)break;if(g===t){i="prev";break}}Le.value=i,ot(t)}function ot(t){const{onActiveNameChange:a,onUpdateValue:i,"onUpdate:value":g}=e;a&&be(a,t),i&&be(i,t),g&&be(g,t),w.value=t}function lt(t){const{onClose:a}=e;a&&be(a,t)}function je(){const{value:t}=c;if(!t)return;const a="transition-disabled";t.classList.add(a),n(),t.classList.remove(a)}const te=z(null);function xe({transitionDisabled:t}){const a=T.value;if(!a)return;t&&a.classList.add("transition-disabled");const i=K();i&&te.value&&(te.value.style.width=`${i.offsetWidth}px`,te.value.style.height=`${i.offsetHeight}px`,te.value.style.transform=`translateX(${i.offsetLeft-ia(getComputedStyle(a).paddingLeft)}px)`,t&&te.value.offsetWidth),t&&a.classList.remove("transition-disabled")}we([v],()=>{e.type==="segment"&&Ce(()=>{xe({transitionDisabled:!1})})}),Ze(()=>{e.type==="segment"&&xe({transitionDisabled:!0})});let Ne=0;function it(t){var a;if(t.contentRect.width===0&&t.contentRect.height===0||Ne===t.contentRect.width)return;Ne=t.contentRect.width;const{type:i}=e;if((i==="line"||i==="bar")&&je(),i!=="segment"){const{placement:g}=e;ye((g==="top"||g==="bottom"?(a=$.value)===null||a===void 0?void 0:a.$el:E.value)||null)}}const st=Pe(it,64);we([()=>e.justifyContent,()=>e.size],()=>{Ce(()=>{const{type:t}=e;(t==="line"||t==="bar")&&je()})});const ae=z(!1);function dt(t){var a;const{target:i,contentRect:{width:g,height:A}}=t,D=i.parentElement.parentElement.offsetWidth,H=i.parentElement.parentElement.offsetHeight,{placement:ne}=e;if(!ae.value)ne==="top"||ne==="bottom"?D<g&&(ae.value=!0):H<A&&(ae.value=!0);else{const{value:se}=_;if(!se)return;ne==="top"||ne==="bottom"?D-g>se.$el.offsetWidth&&(ae.value=!1):H-A>se.$el.offsetHeight&&(ae.value=!1)}ye(((a=$.value)===null||a===void 0?void 0:a.$el)||null)}const ct=Pe(dt,64);function ut(){const{onAdd:t}=e;t&&t(),Ce(()=>{const a=K(),{value:i}=$;!a||!i||i.scrollTo({left:a.offsetLeft,top:0,behavior:"smooth"})})}function ye(t){if(!t)return;const{placement:a}=e;if(a==="top"||a==="bottom"){const{scrollLeft:i,scrollWidth:g,offsetWidth:A}=t;L.value=i<=0,j.value=i+A>=g}else{const{scrollTop:i,scrollHeight:g,offsetHeight:A}=t;L.value=i<=0,j.value=i+A>=g}}const ft=Pe(t=>{ye(t.target)},64);na(We,{triggerRef:V(e,"trigger"),tabStyleRef:V(e,"tabStyle"),tabClassRef:V(e,"tabClass"),addTabStyleRef:V(e,"addTabStyle"),addTabClassRef:V(e,"addTabClass"),paneClassRef:V(e,"paneClass"),paneStyleRef:V(e,"paneStyle"),mergedClsPrefixRef:k,typeRef:V(e,"type"),closableRef:V(e,"closable"),valueRef:v,tabChangeIdRef:N,onBeforeLeaveRef:V(e,"onBeforeLeave"),activateTab:nt,handleClose:lt,handleAdd:ut}),ba(()=>{n(),m()}),Jt(()=>{const{value:t}=B;if(!t)return;const{value:a}=k,i=`${a}-tabs-nav-scroll-wrapper--shadow-start`,g=`${a}-tabs-nav-scroll-wrapper--shadow-end`;L.value?t.classList.remove(i):t.classList.add(i),j.value?t.classList.remove(g):t.classList.add(g)});const bt={syncBarPosition:()=>{n()}},pt=()=>{xe({transitionDisabled:!0})},Fe=le(()=>{const{value:t}=I,{type:a}=e,i={card:"Card",bar:"Bar",line:"Line",segment:"Segment"}[a],g=`${t}${i}`,{self:{barColor:A,closeIconColor:D,closeIconColorHover:H,closeIconColorPressed:ne,tabColor:se,tabBorderColor:vt,paneTextColor:gt,tabFontWeight:ht,tabBorderRadius:mt,tabFontWeightActive:xt,colorSegment:yt,fontWeightStrong:wt,tabColorSegment:Ct,closeSize:kt,closeIconSize:Rt,closeColorHover:St,closeColorPressed:Tt,closeBorderRadius:zt,[U("panePadding",t)]:ue,[U("tabPadding",g)]:$t,[U("tabPaddingVertical",g)]:Pt,[U("tabGap",g)]:_t,[U("tabGap",`${g}Vertical`)]:Et,[U("tabTextColor",a)]:At,[U("tabTextColorActive",a)]:Wt,[U("tabTextColorHover",a)]:Bt,[U("tabTextColorDisabled",a)]:Lt,[U("tabFontSize",t)]:jt},common:{cubicBezierEaseInOut:Nt}}=R.value;return{"--n-bezier":Nt,"--n-color-segment":yt,"--n-bar-color":A,"--n-tab-font-size":jt,"--n-tab-text-color":At,"--n-tab-text-color-active":Wt,"--n-tab-text-color-disabled":Lt,"--n-tab-text-color-hover":Bt,"--n-pane-text-color":gt,"--n-tab-border-color":vt,"--n-tab-border-radius":mt,"--n-close-size":kt,"--n-close-icon-size":Rt,"--n-close-color-hover":St,"--n-close-color-pressed":Tt,"--n-close-border-radius":zt,"--n-close-icon-color":D,"--n-close-icon-color-hover":H,"--n-close-icon-color-pressed":ne,"--n-tab-color":se,"--n-tab-font-weight":ht,"--n-tab-font-weight-active":xt,"--n-tab-padding":$t,"--n-tab-padding-vertical":Pt,"--n-tab-gap":_t,"--n-tab-gap-vertical":Et,"--n-pane-padding-left":fe(ue,"left"),"--n-pane-padding-right":fe(ue,"right"),"--n-pane-padding-top":fe(ue,"top"),"--n-pane-padding-bottom":fe(ue,"bottom"),"--n-font-weight-strong":wt,"--n-tab-color-segment":Ct}}),re=h?Qt("tabs",le(()=>`${I.value[0]}${e.type[0]}`),Fe,e):void 0;return Object.assign({mergedClsPrefix:k,mergedValue:v,renderedNames:new Set,segmentCapsuleElRef:te,tabsPaneWrapperRef:ce,tabsElRef:T,barElRef:c,addTabInstRef:_,xScrollInstRef:$,scrollWrapperElRef:B,addTabFixed:ae,tabWrapperStyle:G,handleNavResize:st,mergedSize:I,handleScroll:ft,handleTabsResize:ct,cssVars:h?void 0:Fe,themeClass:re==null?void 0:re.themeClass,animationDirection:Le,renderNameListRef:Be,yScrollElRef:E,handleSegmentResize:pt,onAnimationBeforeLeave:tt,onAnimationEnter:at,onAnimationAfterEnter:rt,onRender:re==null?void 0:re.onRender},bt)},render(){const{mergedClsPrefix:e,type:r,placement:f,addTabFixed:C,addable:p,mergedSize:S,renderNameListRef:k,onRender:h,paneWrapperClass:y,paneWrapperStyle:R,$slots:{default:T,prefix:c,suffix:B}}=this;h==null||h();const _=T?Te(T()).filter(w=>w.type.__TAB_PANE__===!0):[],$=T?Te(T()).filter(w=>w.type.__TAB__===!0):[],E=!$.length,L=r==="card",j=r==="segment",W=!L&&!j&&this.justifyContent;k.value=[];const I=()=>{const w=d("div",{style:this.tabWrapperStyle,class:`${e}-tabs-wrapper`},W?null:d("div",{class:`${e}-tabs-scroll-padding`,style:f==="top"||f==="bottom"?{width:`${this.tabsPadding}px`}:{height:`${this.tabsPadding}px`}}),E?_.map((v,N)=>(k.value.push(v.props.name),_e(d(Ee,Object.assign({},v.props,{internalCreatedByPane:!0,internalLeftPadded:N!==0&&(!W||W==="center"||W==="start"||W==="end")}),v.children?{default:v.children.tab}:void 0)))):$.map((v,N)=>(k.value.push(v.props.name),_e(N!==0&&!W?Ye(v):v))),!C&&p&&L?Ke(p,(E?_.length:$.length)!==0):null,W?null:d("div",{class:`${e}-tabs-scroll-padding`,style:{width:`${this.tabsPadding}px`}}));return d("div",{ref:"tabsElRef",class:`${e}-tabs-nav-scroll-content`},L&&p?d(Se,{onResize:this.handleTabsResize},{default:()=>w}):w,L?d("div",{class:`${e}-tabs-pad`}):null,L?null:d("div",{ref:"barElRef",class:`${e}-tabs-bar`}))},O=j?"top":f;return d("div",{class:[`${e}-tabs`,this.themeClass,`${e}-tabs--${r}-type`,`${e}-tabs--${S}-size`,W&&`${e}-tabs--flex`,`${e}-tabs--${O}`],style:this.cssVars},d("div",{class:[`${e}-tabs-nav--${r}-type`,`${e}-tabs-nav--${O}`,`${e}-tabs-nav`]},Ie(c,w=>w&&d("div",{class:`${e}-tabs-nav__prefix`},w)),j?d(Se,{onResize:this.handleSegmentResize},{default:()=>d("div",{class:`${e}-tabs-rail`,ref:"tabsElRef"},d("div",{class:`${e}-tabs-capsule`,ref:"segmentCapsuleElRef"},d("div",{class:`${e}-tabs-wrapper`},d("div",{class:`${e}-tabs-tab`}))),E?_.map((w,v)=>(k.value.push(w.props.name),d(Ee,Object.assign({},w.props,{internalCreatedByPane:!0,internalLeftPadded:v!==0}),w.children?{default:w.children.tab}:void 0))):$.map((w,v)=>(k.value.push(w.props.name),v===0?w:Ye(w))))}):d(Se,{onResize:this.handleNavResize},{default:()=>d("div",{class:`${e}-tabs-nav-scroll-wrapper`,ref:"scrollWrapperElRef"},["top","bottom"].includes(O)?d(ya,{ref:"xScrollInstRef",onScroll:this.handleScroll},{default:I}):d("div",{class:`${e}-tabs-nav-y-scroll`,onScroll:this.handleScroll,ref:"yScrollElRef"},I()))}),C&&p&&L?Ke(p,!0):null,Ie(B,w=>w&&d("div",{class:`${e}-tabs-nav__suffix`},w))),E&&(this.animated&&(O==="top"||O==="bottom")?d("div",{ref:"tabsPaneWrapperRef",style:R,class:[`${e}-tabs-pane-wrapper`,y]},Ge(_,this.mergedValue,this.renderedNames,this.onAnimationBeforeLeave,this.onAnimationEnter,this.onAnimationAfterEnter,this.animationDirection)):Ge(_,this.mergedValue,this.renderedNames)))}});function Ge(e,r,f,C,p,S,k){const h=[];return e.forEach(y=>{const{name:R,displayDirective:T,"display-directive":c}=y.props,B=$=>T===$||c===$,_=r===R;if(y.key!==void 0&&(y.key=R),_||B("show")||B("show:lazy")&&f.has(R)){f.has(R)||f.add(R);const $=!B("if");h.push($?ea(y,[[ra,_]]):y)}}),k?d(ta,{name:`${k}-transition`,onBeforeLeave:C,onEnter:p,onAfterEnter:S},{default:()=>h}):h}function Ke(e,r){return d(Ee,{ref:"addTabInstRef",key:"__addable",name:"__addable",internalCreatedByPane:!0,internalAddable:!0,internalLeftPadded:r,disabled:typeof e=="object"&&e.disabled})}function Ye(e){const r=aa(e);return r.props?r.props.internalLeftPadded=!0:r.props={internalLeftPadded:!0},r}function _e(e){return Array.isArray(e.dynamicProps)?e.dynamicProps.includes("internalLeftPadded")||e.dynamicProps.push("internalLeftPadded"):e.dynamicProps=["internalLeftPadded"],e}const Ia={xmlns:"http://www.w3.org/2000/svg","xmlns:xlink":"http://www.w3.org/1999/xlink",viewBox:"0 0 512 512"},Oa=ee("path",{d:"M434.67 285.59v-29.8c0-98.73-80.24-178.79-179.2-178.79a179 179 0 0 0-140.14 67.36m-38.53 82v29.8C76.8 355 157 435 256 435a180.45 180.45 0 0 0 140-66.92",fill:"none",stroke:"currentColor","stroke-linecap":"round","stroke-linejoin":"round","stroke-width":"32"},null,-1),Ma=ee("path",{fill:"none",stroke:"currentColor","stroke-linecap":"round","stroke-linejoin":"round","stroke-width":"32",d:"M32 256l44-44l46 44"},null,-1),Da=ee("path",{fill:"none",stroke:"currentColor","stroke-linecap":"round","stroke-linejoin":"round","stroke-width":"32",d:"M480 256l-44 44l-46-44"},null,-1),Ha=[Oa,Ma,Da],Ua=Z({name:"SyncOutline",render:function(r,f){return ie(),Ae("svg",Ia,Ha)}}),Va={xmlns:"http://www.w3.org/2000/svg","xmlns:xlink":"http://www.w3.org/1999/xlink",viewBox:"0 0 512 512"},Xa=ee("path",{d:"M85.57 446.25h340.86a32 32 0 0 0 28.17-47.17L284.18 82.58c-12.09-22.44-44.27-22.44-56.36 0L57.4 399.08a32 32 0 0 0 28.17 47.17z",fill:"none",stroke:"currentColor","stroke-linecap":"round","stroke-linejoin":"round","stroke-width":"32"},null,-1),qa=ee("path",{d:"M250.26 195.39l5.74 122l5.73-121.95a5.74 5.74 0 0 0-5.79-6h0a5.74 5.74 0 0 0-5.68 5.95z",fill:"none",stroke:"currentColor","stroke-linecap":"round","stroke-linejoin":"round","stroke-width":"32"},null,-1),Ga=ee("path",{d:"M256 397.25a20 20 0 1 1 20-20a20 20 0 0 1-20 20z",fill:"currentColor"},null,-1),Ka=[Xa,qa,Ga],Ya=Z({name:"WarningOutline",render:function(r,f){return ie(),Ae("svg",Va,Ka)}}),hr=Z({__name:"Certificates",setup(e){const r=va(),f=oa(),C=z(!1),p=z([]),S=z([]),k=z(!1),h=z(null),y=z(!1),R=z(null),T=z("file"),c=z({domain:"",certFile:"",keyFile:"",certContent:"",keyContent:"",remark:"",autoRenew:!1});function B(o){if(!o)return!1;const n=new Date(o);return!Number.isNaN(n.getTime())&&n.getUTCFullYear()>2e3}function _(o){return B(o)?new Date(o).toLocaleDateString("zh-CN"):"-"}function $(o){if(!B(o))return 1/0;const n=new Date(o),m=new Date;return Math.ceil((n.getTime()-m.getTime())/(1e3*60*60*24))}function E(o){const n=$(o);return n<0?"error":n<30?"warning":"success"}function L(o){const n=$(o);return n<0?`已过期 ${-n} 天`:n===0?"今天过期":n<30?`${n} 天后过期`:_(o)}const j=le(()=>{if(!k.value)return p.value;const o=new Set(S.value.map(n=>n.id));return p.value.filter(n=>o.has(n.id))}),W=[{title:"ID",key:"id",width:60},{title:"域名",key:"domain",ellipsis:{tooltip:!0}},{title:"备注",key:"remark",ellipsis:{tooltip:!0},render:o=>o.remark||"-"},{title:"过期时间",key:"expiresAt",width:150,render:o=>d(Ue,{type:E(o.expiresAt),size:"small"},{default:()=>L(o.expiresAt)})},{title:"自动续期",key:"autoRenew",width:90,render:o=>d(Ue,{type:o.autoRenew?"success":"default",size:"small"},{default:()=>o.autoRenew?"是":"否"})},{title:"操作",key:"actions",width:210,render:o=>d(pe,{size:"small"},{default:()=>[d(X,{size:"small",quaternary:!0,onClick:()=>N(o)},{icon:()=>d(oe,null,{default:()=>d(pa)})}),d(X,{size:"small",quaternary:!0,onClick:()=>K(o.id)},{icon:()=>d(oe,null,{default:()=>d(Ua)})}),d(X,{size:"small",quaternary:!0,type:"primary",onClick:()=>he(o.id)},{default:()=>"续签"}),d(ma,{onPositiveClick:()=>ge(o.id)},{trigger:()=>d(X,{size:"small",quaternary:!0,type:"error"},{icon:()=>d(oe,null,{default:()=>d(ca)})}),default:()=>"确定删除该证书?"})]})}];async function I(){C.value=!0;try{const o=await Q.list();p.value=o.data.data||[]}catch(o){r.error(o.message||"获取列表失败")}finally{C.value=!1}}async function O(){try{const o=await Q.getExpiring(30);S.value=o.data.data||[]}catch{}}async function w(){try{const o=await Q.getAcmeStatus();h.value=o.data.data||null}catch{h.value=null}}function v(){R.value=null,T.value="file",c.value={domain:"",certFile:"",keyFile:"",certContent:"",keyContent:"",remark:"",autoRenew:!1},y.value=!0}function N(o){R.value=o,T.value="file",c.value={domain:o.domain,certFile:o.certFile,keyFile:o.keyFile,certContent:o.certContent,keyContent:o.keyContent,remark:o.remark,autoRenew:o.autoRenew,expiresAt:o.expiresAt},y.value=!0}async function G(){if(!c.value.domain){r.warning("请输入域名");return}if(c.value.autoRenew&&h.value&&!h.value.configured){r.error("ACME 未配置完成，请先到系统设置完成 ACME 配置");return}try{let o=null;R.value?(o=(await Q.update(R.value.id,c.value)).data.data||null,r.success("更新成功")):(o=(await Q.create(c.value)).data.data||null,r.success("添加成功")),o!=null&&o.certFile&&(o!=null&&o.keyFile)&&r.info(`证书已落盘: ${o.certFile}`),y.value=!1,I(),O()}catch(o){r.error(o.message||"操作失败")}}async function K(o){try{await Q.reload(o),r.success("证书信息已刷新"),I(),O()}catch(n){r.error(n.message||"刷新失败")}}async function ge(o){try{await Q.delete(o),r.success("删除成功"),I()}catch(n){r.error(n.message||"删除失败")}}async function he(o){try{await Q.renew(o),r.success("续签成功"),I(),O(),w()}catch(n){r.error(n.message||"续签失败")}}return Ze(()=>{I(),O(),w()}),(o,n)=>(ie(),Ae("div",null,[u(s(pe),{justify:"space-between",align:"center",style:{"margin-bottom":"16px"}},{default:x(()=>[n[17]||(n[17]=ee("h2",{style:{margin:"0"}},"证书管理",-1)),u(s(pe),null,{default:x(()=>[u(s(X),{onClick:I},{icon:x(()=>[u(s(oe),{component:s(sa)},null,8,["component"])]),default:x(()=>[n[15]||(n[15]=Y(" 刷新 ",-1))]),_:1}),u(s(X),{onClick:n[0]||(n[0]=m=>k.value=!k.value)},{default:x(()=>[Y(de(k.value?"显示全部":"仅看30天内过期"),1)]),_:1}),u(s(X),{type:"primary",onClick:v},{icon:x(()=>[u(s(oe),{component:s(da)},null,8,["component"])]),default:x(()=>[n[16]||(n[16]=Y(" 添加证书 ",-1))]),_:1})]),_:1})]),_:1}),S.value.length>0?(ie(),ke(s(ze),{key:0,type:"warning",style:{"margin-bottom":"16px"}},{icon:x(()=>[u(s(oe),{component:s(Ya)},null,8,["component"])]),default:x(()=>[Y(" 有 "+de(S.value.length)+" 个证书将在 30 天内过期： "+de(S.value.map(m=>m.domain).join(", ")),1)]),_:1})):Re("",!0),h.value&&!h.value.configured?(ie(),ke(s(ze),{key:1,type:"info",style:{"margin-bottom":"16px"}},{default:x(()=>[Y(" 自动续签尚未配置完成："+de(h.value.missing.join("，"))+"。 ",1),u(s(X),{text:"",type:"primary",onClick:n[1]||(n[1]=m=>s(f).push("/settings"))},{default:x(()=>[...n[18]||(n[18]=[Y("去系统设置配置 ACME",-1)])]),_:1})]),_:1})):Re("",!0),u(s(ga),{"scroll-x":860,columns:W,data:j.value,loading:C.value,bordered:!1,"row-key":m=>m.id},null,8,["data","loading","row-key"]),u(s(ha),{show:y.value,"onUpdate:show":n[14]||(n[14]=m=>y.value=m),title:R.value?"编辑证书":"添加证书",preset:"card",style:{width:"600px"}},{footer:x(()=>[u(s(pe),{justify:"end"},{default:x(()=>[u(s(X),{onClick:n[13]||(n[13]=m=>y.value=!1)},{default:x(()=>[...n[20]||(n[20]=[Y("取消",-1)])]),_:1}),u(s(X),{type:"primary",onClick:G},{default:x(()=>[Y(de(R.value?"保存":"添加"),1)]),_:1})]),_:1})]),default:x(()=>[u(s(Fa),{type:"line",value:T.value,"onUpdate:value":n[12]||(n[12]=m=>T.value=m)},{default:x(()=>[u(s(qe),{name:"file",tab:"文件路径"},{default:x(()=>[u(s(De),{"label-placement":"left","label-width":"100"},{default:x(()=>[u(s(M),{label:"域名"},{default:x(()=>[u(s(q),{value:c.value.domain,"onUpdate:value":n[2]||(n[2]=m=>c.value.domain=m),placeholder:"例如: example.com"},null,8,["value"])]),_:1}),u(s(M),{label:"证书文件"},{default:x(()=>[u(s(q),{value:c.value.certFile,"onUpdate:value":n[3]||(n[3]=m=>c.value.certFile=m),placeholder:"证书文件路径 (.crt/.pem)"},null,8,["value"])]),_:1}),u(s(M),{label:"私钥文件"},{default:x(()=>[u(s(q),{value:c.value.keyFile,"onUpdate:value":n[4]||(n[4]=m=>c.value.keyFile=m),placeholder:"私钥文件路径 (.key)"},null,8,["value"])]),_:1}),u(s(M),{label:"备注"},{default:x(()=>[u(s(q),{value:c.value.remark,"onUpdate:value":n[5]||(n[5]=m=>c.value.remark=m),placeholder:"可选"},null,8,["value"])]),_:1}),u(s(M),{label:"自动续期"},{default:x(()=>[u(s(He),{value:c.value.autoRenew,"onUpdate:value":n[6]||(n[6]=m=>c.value.autoRenew=m)},null,8,["value"])]),_:1})]),_:1})]),_:1}),u(s(qe),{name:"content",tab:"直接输入"},{default:x(()=>[R.value?(ie(),ke(s(ze),{key:0,type:"info",style:{"margin-bottom":"12px"}},{default:x(()=>[...n[19]||(n[19]=[Y(" 已保存的证书/私钥原文不会回显（安全考虑）。如需修改，请重新粘贴新的证书与私钥内容后保存。 ",-1)])]),_:1})):Re("",!0),u(s(De),{"label-placement":"left","label-width":"100"},{default:x(()=>[u(s(M),{label:"域名"},{default:x(()=>[u(s(q),{value:c.value.domain,"onUpdate:value":n[7]||(n[7]=m=>c.value.domain=m),placeholder:"例如: example.com"},null,8,["value"])]),_:1}),u(s(M),{label:"证书内容"},{default:x(()=>[u(s(q),{value:c.value.certContent,"onUpdate:value":n[8]||(n[8]=m=>c.value.certContent=m),type:"textarea",rows:6,placeholder:"粘贴证书内容 (-----BEGIN CERTIFICATE-----...)"},null,8,["value"])]),_:1}),u(s(M),{label:"私钥内容"},{default:x(()=>[u(s(q),{value:c.value.keyContent,"onUpdate:value":n[9]||(n[9]=m=>c.value.keyContent=m),type:"textarea",rows:6,placeholder:"粘贴私钥内容 (-----BEGIN PRIVATE KEY-----...)"},null,8,["value"])]),_:1}),u(s(M),{label:"证书路径"},{default:x(()=>[u(s(q),{value:c.value.certFile||"",readonly:"",placeholder:"保存后自动生成（如 data/certs/*.crt）"},null,8,["value"])]),_:1}),u(s(M),{label:"私钥路径"},{default:x(()=>[u(s(q),{value:c.value.keyFile||"",readonly:"",placeholder:"保存后自动生成（如 data/certs/*.key）"},null,8,["value"])]),_:1}),u(s(M),{label:"备注"},{default:x(()=>[u(s(q),{value:c.value.remark,"onUpdate:value":n[10]||(n[10]=m=>c.value.remark=m),placeholder:"可选"},null,8,["value"])]),_:1}),u(s(M),{label:"自动续期"},{default:x(()=>[u(s(He),{value:c.value.autoRenew,"onUpdate:value":n[11]||(n[11]=m=>c.value.autoRenew=m)},null,8,["value"])]),_:1})]),_:1})]),_:1})]),_:1},8,["value"])]),_:1},8,["show","title"])]))}});export{hr as default};
