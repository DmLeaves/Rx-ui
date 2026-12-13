import{aX as U,r as S,aY as ge,n as ve,X as ze,t as L,y as T,A as R,z as E,ap as je,aZ as Ae,d as te,h as d,aO as A,a3 as Ee,aP as Ie,i as me,j as Ne,C as V,D as pe,p as $,aa as De,a9 as Le,ab as _e,a8 as ie,a_ as He,ae as Xe,ao as qe,ak as Ye,_ as Ke,m as Ue,g as Z,T as be,v as se,l as W,q as J,an as ae,F as _,H as le,s as K,B as Ve,a$ as We}from"./index-CX9tYCgy.js";import{c as Ge,N as Ze,d as Je}from"./FormItem-CuF43HmS.js";import{d as I,o as N,q as Ce,j as G,B as re,e as ce,n as Qe,S as et,f as tt,c as X,l as nt}from"./request-DU2aCk7v.js";import{i as ye,n as ke,q as ot,F as it,c as st,r as Q,s as we,m as at,a as lt,p as rt,z as ct,L as dt,e as ut,t as ft}from"./Popover-CVuMH4AK.js";import{u as ht,a as gt}from"./use-lock-html-scroll-bQtFYXHs.js";import{f as vt}from"./Select-xDPnXgfM.js";const D=S(null);function de(e){if(e.clientX>0||e.clientY>0)D.value={x:e.clientX,y:e.clientY};else{const{target:l}=e;if(l instanceof Element){const{left:i,top:r,width:m,height:g}=l.getBoundingClientRect();i>0||r>0?D.value={x:i+m/2,y:r+g/2}:D.value={x:0,y:0}}else D.value=null}}let q=0,ue=!0;function mt(){if(!ye)return U(S(null));q===0&&I("click",document,de,!0);const e=()=>{q+=1};return ue&&(ue=ke())?(ge(e),ve(()=>{q-=1,q===0&&N("click",document,de,!0)})):e(),U(D)}const pt=S(void 0);let Y=0;function fe(){pt.value=Date.now()}let he=!0;function bt(e){if(!ye)return U(S(!1));const l=S(!1);let i=null;function r(){i!==null&&window.clearTimeout(i)}function m(){r(),l.value=!0,i=window.setTimeout(()=>{l.value=!1},e)}Y===0&&I("click",window,fe,!0);const g=()=>{Y+=1,I("click",window,m,!0)};return he&&(he=ke())?(ge(g),ve(()=>{Y-=1,Y===0&&N("click",window,fe,!0),N("click",window,m,!0),r()})):g(),U(l)}const Ct=ze("n-dialog-provider"),ne={icon:Function,type:{type:String,default:"default"},title:[String,Function],closable:{type:Boolean,default:!0},negativeText:String,positiveText:String,positiveButtonProps:Object,negativeButtonProps:Object,content:[String,Function],action:Function,showIcon:{type:Boolean,default:!0},loading:Boolean,bordered:Boolean,iconPlacement:String,titleClass:[String,Array],titleStyle:[String,Object],contentClass:[String,Array],contentStyle:[String,Object],actionClass:[String,Array],actionStyle:[String,Object],onPositiveClick:Function,onNegativeClick:Function,onClose:Function,closeFocusable:Boolean},yt=Ce(ne),kt=L([T("dialog",`
 --n-icon-margin: var(--n-icon-margin-top) var(--n-icon-margin-right) var(--n-icon-margin-bottom) var(--n-icon-margin-left);
 word-break: break-word;
 line-height: var(--n-line-height);
 position: relative;
 background: var(--n-color);
 color: var(--n-text-color);
 box-sizing: border-box;
 margin: auto;
 border-radius: var(--n-border-radius);
 padding: var(--n-padding);
 transition: 
 border-color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 `,[R("icon",`
 color: var(--n-icon-color);
 `),E("bordered",`
 border: var(--n-border);
 `),E("icon-top",[R("close",`
 margin: var(--n-close-margin);
 `),R("icon",`
 margin: var(--n-icon-margin);
 `),R("content",`
 text-align: center;
 `),R("title",`
 justify-content: center;
 `),R("action",`
 justify-content: center;
 `)]),E("icon-left",[R("icon",`
 margin: var(--n-icon-margin);
 `),E("closable",[R("title",`
 padding-right: calc(var(--n-close-size) + 6px);
 `)])]),R("close",`
 position: absolute;
 right: 0;
 top: 0;
 margin: var(--n-close-margin);
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 z-index: 1;
 `),R("content",`
 font-size: var(--n-font-size);
 margin: var(--n-content-margin);
 position: relative;
 word-break: break-word;
 `,[E("last","margin-bottom: 0;")]),R("action",`
 display: flex;
 justify-content: flex-end;
 `,[L("> *:not(:last-child)",`
 margin-right: var(--n-action-space);
 `)]),R("icon",`
 font-size: var(--n-icon-size);
 transition: color .3s var(--n-bezier);
 `),R("title",`
 transition: color .3s var(--n-bezier);
 display: flex;
 align-items: center;
 font-size: var(--n-title-font-size);
 font-weight: var(--n-title-font-weight);
 color: var(--n-title-text-color);
 `),T("dialog-icon-container",`
 display: flex;
 justify-content: center;
 `)]),je(T("dialog",`
 width: 446px;
 max-width: calc(100vw - 32px);
 `)),T("dialog",[Ae(`
 width: 446px;
 max-width: calc(100vw - 32px);
 `)])]),wt={default:()=>d(ie,null),info:()=>d(ie,null),success:()=>d(_e,null),warning:()=>d(Le,null),error:()=>d(De,null)},xt=te({name:"Dialog",alias:["NimbusConfirmCard","Confirm"],props:Object.assign(Object.assign({},V.props),ne),slots:Object,setup(e){const{mergedComponentPropsRef:l,mergedClsPrefixRef:i,inlineThemeDisabled:r,mergedRtlRef:m}=me(e),g=Ne("Dialog",m,i),b=$(()=>{var u,f;const{iconPlacement:w}=e;return w||((f=(u=l==null?void 0:l.value)===null||u===void 0?void 0:u.Dialog)===null||f===void 0?void 0:f.iconPlacement)||"left"});function p(u){const{onPositiveClick:f}=e;f&&f(u)}function s(u){const{onNegativeClick:f}=e;f&&f(u)}function x(){const{onClose:u}=e;u&&u()}const k=V("Dialog","-dialog",kt,He,e,i),C=$(()=>{const{type:u}=e,f=b.value,{common:{cubicBezierEaseInOut:w},self:{fontSize:P,lineHeight:y,border:a,titleTextColor:O,textColor:F,color:v,closeBorderRadius:t,closeColorHover:o,closeColorPressed:n,closeIconColor:h,closeIconColorHover:B,closeIconColorPressed:M,closeIconSize:z,borderRadius:j,titleFontWeight:xe,titleFontSize:Pe,padding:Be,iconSize:Re,actionSpace:Se,contentMargin:Oe,closeSize:Fe,[f==="top"?"iconMarginIconTop":"iconMargin"]:Me,[f==="top"?"closeMarginIconTop":"closeMargin"]:$e,[Xe("iconColor",u)]:Te}}=k.value,H=Qe(Me);return{"--n-font-size":P,"--n-icon-color":Te,"--n-bezier":w,"--n-close-margin":$e,"--n-icon-margin-top":H.top,"--n-icon-margin-right":H.right,"--n-icon-margin-bottom":H.bottom,"--n-icon-margin-left":H.left,"--n-icon-size":Re,"--n-close-size":Fe,"--n-close-icon-size":z,"--n-close-border-radius":t,"--n-close-color-hover":o,"--n-close-color-pressed":n,"--n-close-icon-color":h,"--n-close-icon-color-hover":B,"--n-close-icon-color-pressed":M,"--n-color":v,"--n-text-color":F,"--n-border-radius":j,"--n-padding":Be,"--n-line-height":y,"--n-border":a,"--n-content-margin":Oe,"--n-title-font-size":Pe,"--n-title-font-weight":xe,"--n-title-text-color":O,"--n-action-space":Se}}),c=r?pe("dialog",$(()=>`${e.type[0]}${b.value[0]}`),C,e):void 0;return{mergedClsPrefix:i,rtlEnabled:g,mergedIconPlacement:b,mergedTheme:k,handlePositiveClick:p,handleNegativeClick:s,handleCloseClick:x,cssVars:r?void 0:C,themeClass:c==null?void 0:c.themeClass,onRender:c==null?void 0:c.onRender}},render(){var e;const{bordered:l,mergedIconPlacement:i,cssVars:r,closable:m,showIcon:g,title:b,content:p,action:s,negativeText:x,positiveText:k,positiveButtonProps:C,negativeButtonProps:c,handlePositiveClick:u,handleNegativeClick:f,mergedTheme:w,loading:P,type:y,mergedClsPrefix:a}=this;(e=this.onRender)===null||e===void 0||e.call(this);const O=g?d(Ee,{clsPrefix:a,class:`${a}-dialog__icon`},{default:()=>G(this.$slots.icon,v=>v||(this.icon?A(this.icon):wt[this.type]()))}):null,F=G(this.$slots.action,v=>v||k||x||s?d("div",{class:[`${a}-dialog__action`,this.actionClass],style:this.actionStyle},v||(s?[A(s)]:[this.negativeText&&d(re,Object.assign({theme:w.peers.Button,themeOverrides:w.peerOverrides.Button,ghost:!0,size:"small",onClick:f},c),{default:()=>A(this.negativeText)}),this.positiveText&&d(re,Object.assign({theme:w.peers.Button,themeOverrides:w.peerOverrides.Button,size:"small",type:y==="default"?"primary":y,disabled:P,loading:P,onClick:u},C),{default:()=>A(this.positiveText)})])):null);return d("div",{class:[`${a}-dialog`,this.themeClass,this.closable&&`${a}-dialog--closable`,`${a}-dialog--icon-${i}`,l&&`${a}-dialog--bordered`,this.rtlEnabled&&`${a}-dialog--rtl`],style:r,role:"dialog"},m?G(this.$slots.close,v=>{const t=[`${a}-dialog__close`,this.rtlEnabled&&`${a}-dialog--rtl`];return v?d("div",{class:t},v):d(Ie,{focusable:this.closeFocusable,clsPrefix:a,class:t,onClick:this.handleCloseClick})}):null,g&&i==="top"?d("div",{class:`${a}-dialog-icon-container`},O):null,d("div",{class:[`${a}-dialog__title`,this.titleClass],style:this.titleStyle},g&&i==="left"?O:null,ce(this.$slots.header,()=>[A(b)])),d("div",{class:[`${a}-dialog__content`,F?"":`${a}-dialog__content--last`,this.contentClass],style:this.contentStyle},ce(this.$slots.default,()=>[A(p)])),F)}}),ee="n-draggable";function Pt(e,l){let i;const r=$(()=>e.value!==!1),m=$(()=>r.value?ee:""),g=$(()=>{const s=e.value;return s===!0||s===!1?!0:s?s.bounds!=="none":!0});function b(s){const x=s.querySelector(`.${ee}`);if(!x||!m.value)return;let k=0,C=0,c=0,u=0,f=0,w=0,P,y=null,a=null;function O(o){o.preventDefault(),P=o;const{x:n,y:h,right:B,bottom:M}=s.getBoundingClientRect();C=n,u=h,k=window.innerWidth-B,c=window.innerHeight-M;const{left:z,top:j}=s.style;f=+j.slice(0,-2),w=+z.slice(0,-2)}function F(){a&&(s.style.top=`${a.y}px`,s.style.left=`${a.x}px`,a=null),y=null}function v(o){if(!P)return;const{clientX:n,clientY:h}=P;let B=o.clientX-n,M=o.clientY-h;g.value&&(B>k?B=k:-B>C&&(B=-C),M>c?M=c:-M>u&&(M=-u));const z=B+w,j=M+f;a={x:z,y:j},y||(y=requestAnimationFrame(F))}function t(){P=void 0,y&&(cancelAnimationFrame(y),y=null),a&&(s.style.top=`${a.y}px`,s.style.left=`${a.x}px`,a=null),l.onEnd(s)}I("mousedown",x,O),I("mousemove",window,v),I("mouseup",window,t),i=()=>{y&&cancelAnimationFrame(y),N("mousedown",x,O),N("mousemove",window,v),N("mouseup",window,t)}}function p(){i&&(i(),i=void 0)}return qe(p),{stopDrag:p,startDrag:b,draggableRef:r,draggableClassRef:m}}const oe=Object.assign(Object.assign({},Ge),ne),Bt=Ce(oe),Rt=te({name:"ModalBody",inheritAttrs:!1,slots:Object,props:Object.assign(Object.assign({show:{type:Boolean,required:!0},preset:String,displayDirective:{type:String,required:!0},trapFocus:{type:Boolean,default:!0},autoFocus:{type:Boolean,default:!0},blockScroll:Boolean,draggable:{type:[Boolean,Object],default:!1},maskHidden:Boolean},oe),{renderMask:Function,onClickoutside:Function,onBeforeLeave:{type:Function,required:!0},onAfterLeave:{type:Function,required:!0},onPositiveClick:{type:Function,required:!0},onNegativeClick:{type:Function,required:!0},onClose:{type:Function,required:!0},onAfterEnter:Function,onEsc:Function}),setup(e){const l=S(null),i=S(null),r=S(e.show),m=S(null),g=S(null),b=J(we);let p=null;W(_(e,"show"),n=>{n&&(p=b.getMousePosition())},{immediate:!0});const{stopDrag:s,startDrag:x,draggableRef:k,draggableClassRef:C}=Pt(_(e,"draggable"),{onEnd:n=>{w(n)}}),c=$(()=>le([e.titleClass,C.value])),u=$(()=>le([e.headerClass,C.value]));W(_(e,"show"),n=>{n&&(r.value=!0)}),ht($(()=>e.blockScroll&&r.value));function f(){if(b.transformOriginRef.value==="center")return"";const{value:n}=m,{value:h}=g;if(n===null||h===null)return"";if(i.value){const B=i.value.containerScrollTop;return`${n}px ${h+B}px`}return""}function w(n){if(b.transformOriginRef.value==="center"||!p||!i.value)return;const h=i.value.containerScrollTop,{offsetLeft:B,offsetTop:M}=n,z=p.y,j=p.x;m.value=-(B-j),g.value=-(M-z-h),n.style.transformOrigin=f()}function P(n){ae(()=>{w(n)})}function y(n){n.style.transformOrigin=f(),e.onBeforeLeave()}function a(n){const h=n;k.value&&x(h),e.onAfterEnter&&e.onAfterEnter(h)}function O(){r.value=!1,m.value=null,g.value=null,s(),e.onAfterLeave()}function F(){const{onClose:n}=e;n&&n()}function v(){e.onNegativeClick()}function t(){e.onPositiveClick()}const o=S(null);return W(o,n=>{n&&ae(()=>{const h=n.el;h&&l.value!==h&&(l.value=h)})}),K(at,l),K(lt,null),K(rt,null),{mergedTheme:b.mergedThemeRef,appear:b.appearRef,isMounted:b.isMountedRef,mergedClsPrefix:b.mergedClsPrefixRef,bodyRef:l,scrollbarRef:i,draggableClass:C,displayed:r,childNodeRef:o,cardHeaderClass:u,dialogTitleClass:c,handlePositiveClick:t,handleNegativeClick:v,handleCloseClick:F,handleAfterEnter:a,handleAfterLeave:O,handleBeforeLeave:y,handleEnter:P}},render(){const{$slots:e,$attrs:l,handleEnter:i,handleAfterEnter:r,handleAfterLeave:m,handleBeforeLeave:g,preset:b,mergedClsPrefix:p}=this;let s=null;if(!b){if(s=ot("default",e.default,{draggableClass:this.draggableClass}),!s){Ye("modal","default slot is empty");return}s=Ke(s),s.props=Ue({class:`${p}-modal`},l,s.props||{})}return this.displayDirective==="show"||this.displayed||this.show?Z(d("div",{role:"none",class:[`${p}-modal-body-wrapper`,this.maskHidden&&`${p}-modal-body-wrapper--mask-hidden`]},d(et,{ref:"scrollbarRef",theme:this.mergedTheme.peers.Scrollbar,themeOverrides:this.mergedTheme.peerOverrides.Scrollbar,contentClass:`${p}-modal-scroll-content`},{default:()=>{var x;return[(x=this.renderMask)===null||x===void 0?void 0:x.call(this),d(it,{disabled:!this.trapFocus||this.maskHidden,active:this.show,onEsc:this.onEsc,autoFocus:this.autoFocus},{default:()=>{var k;return d(be,{name:"fade-in-scale-up-transition",appear:(k=this.appear)!==null&&k!==void 0?k:this.isMounted,onEnter:i,onAfterEnter:r,onAfterLeave:m,onBeforeLeave:g},{default:()=>{const C=[[se,this.show]],{onClickoutside:c}=this;return c&&C.push([st,this.onClickoutside,void 0,{capture:!0}]),Z(this.preset==="confirm"||this.preset==="dialog"?d(xt,Object.assign({},this.$attrs,{class:[`${p}-modal`,this.$attrs.class],ref:"bodyRef",theme:this.mergedTheme.peers.Dialog,themeOverrides:this.mergedTheme.peerOverrides.Dialog},Q(this.$props,yt),{titleClass:this.dialogTitleClass,"aria-modal":"true"}),e):this.preset==="card"?d(Ze,Object.assign({},this.$attrs,{ref:"bodyRef",class:[`${p}-modal`,this.$attrs.class],theme:this.mergedTheme.peers.Card,themeOverrides:this.mergedTheme.peerOverrides.Card},Q(this.$props,Je),{headerClass:this.cardHeaderClass,"aria-modal":"true",role:"dialog"}),e):this.childNodeRef=s,C)}})}})]}})),[[se,this.displayDirective==="if"||this.displayed||this.show]]):null}}),St=L([T("modal-container",`
 position: fixed;
 left: 0;
 top: 0;
 height: 0;
 width: 0;
 display: flex;
 `),T("modal-mask",`
 position: fixed;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 background-color: rgba(0, 0, 0, .4);
 `,[tt({enterDuration:".25s",leaveDuration:".25s",enterCubicBezier:"var(--n-bezier-ease-out)",leaveCubicBezier:"var(--n-bezier-ease-out)"})]),T("modal-body-wrapper",`
 position: fixed;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 overflow: visible;
 `,[T("modal-scroll-content",`
 min-height: 100%;
 display: flex;
 position: relative;
 `),E("mask-hidden","pointer-events: none;",[T("modal-scroll-content",[L("> *",`
 pointer-events: all;
 `)])])]),T("modal",`
 position: relative;
 align-self: center;
 color: var(--n-text-color);
 margin: auto;
 box-shadow: var(--n-box-shadow);
 `,[vt({duration:".25s",enterScale:".5"}),L(`.${ee}`,`
 cursor: move;
 user-select: none;
 `)])]),Ot=Object.assign(Object.assign(Object.assign(Object.assign({},V.props),{show:Boolean,showMask:{type:Boolean,default:!0},maskClosable:{type:Boolean,default:!0},preset:String,to:[String,Object],displayDirective:{type:String,default:"if"},transformOrigin:{type:String,default:"mouse"},zIndex:Number,autoFocus:{type:Boolean,default:!0},trapFocus:{type:Boolean,default:!0},closeOnEsc:{type:Boolean,default:!0},blockScroll:{type:Boolean,default:!0}}),oe),{draggable:[Boolean,Object],onEsc:Function,"onUpdate:show":[Function,Array],onUpdateShow:[Function,Array],onAfterEnter:Function,onBeforeLeave:Function,onAfterLeave:Function,onClose:Function,onPositiveClick:Function,onNegativeClick:Function,onMaskClick:Function,internalDialog:Boolean,internalModal:Boolean,internalAppear:{type:Boolean,default:void 0},overlayStyle:[String,Object],onBeforeHide:Function,onAfterHide:Function,onHide:Function,unstableShowMask:{type:Boolean,default:void 0}}),At=te({name:"Modal",inheritAttrs:!1,props:Ot,slots:Object,setup(e){const l=S(null),{mergedClsPrefixRef:i,namespaceRef:r,inlineThemeDisabled:m}=me(e),g=V("Modal","-modal",St,We,e,i),b=bt(64),p=mt(),s=Ve(),x=e.internalDialog?J(Ct,null):null,k=e.internalModal?J(ft,null):null,C=gt();function c(t){const{onUpdateShow:o,"onUpdate:show":n,onHide:h}=e;o&&X(o,t),n&&X(n,t),h&&!t&&h(t)}function u(){const{onClose:t}=e;t?Promise.resolve(t()).then(o=>{o!==!1&&c(!1)}):c(!1)}function f(){const{onPositiveClick:t}=e;t?Promise.resolve(t()).then(o=>{o!==!1&&c(!1)}):c(!1)}function w(){const{onNegativeClick:t}=e;t?Promise.resolve(t()).then(o=>{o!==!1&&c(!1)}):c(!1)}function P(){const{onBeforeLeave:t,onBeforeHide:o}=e;t&&X(t),o&&o()}function y(){const{onAfterLeave:t,onAfterHide:o}=e;t&&X(t),o&&o()}function a(t){var o;const{onMaskClick:n}=e;n&&n(t),e.maskClosable&&!((o=l.value)===null||o===void 0)&&o.contains(nt(t))&&c(!1)}function O(t){var o;(o=e.onEsc)===null||o===void 0||o.call(e),e.show&&e.closeOnEsc&&ut(t)&&(C.value||c(!1))}K(we,{getMousePosition:()=>{const t=x||k;if(t){const{clickedRef:o,clickedPositionRef:n}=t;if(o.value&&n.value)return n.value}return b.value?p.value:null},mergedClsPrefixRef:i,mergedThemeRef:g,isMountedRef:s,appearRef:_(e,"internalAppear"),transformOriginRef:_(e,"transformOrigin")});const F=$(()=>{const{common:{cubicBezierEaseOut:t},self:{boxShadow:o,color:n,textColor:h}}=g.value;return{"--n-bezier-ease-out":t,"--n-box-shadow":o,"--n-color":n,"--n-text-color":h}}),v=m?pe("theme-class",void 0,F,e):void 0;return{mergedClsPrefix:i,namespace:r,isMounted:s,containerRef:l,presetProps:$(()=>Q(e,Bt)),handleEsc:O,handleAfterLeave:y,handleClickoutside:a,handleBeforeLeave:P,doUpdateShow:c,handleNegativeClick:w,handlePositiveClick:f,handleCloseClick:u,cssVars:m?void 0:F,themeClass:v==null?void 0:v.themeClass,onRender:v==null?void 0:v.onRender}},render(){const{mergedClsPrefix:e}=this;return d(dt,{to:this.to,show:this.show},{default:()=>{var l;(l=this.onRender)===null||l===void 0||l.call(this);const{showMask:i}=this;return Z(d("div",{role:"none",ref:"containerRef",class:[`${e}-modal-container`,this.themeClass,this.namespace],style:this.cssVars},d(Rt,Object.assign({style:this.overlayStyle},this.$attrs,{ref:"bodyWrapper",displayDirective:this.displayDirective,show:this.show,preset:this.preset,autoFocus:this.autoFocus,trapFocus:this.trapFocus,draggable:this.draggable,blockScroll:this.blockScroll,maskHidden:!i},this.presetProps,{onEsc:this.handleEsc,onClose:this.handleCloseClick,onNegativeClick:this.handleNegativeClick,onPositiveClick:this.handlePositiveClick,onBeforeLeave:this.handleBeforeLeave,onAfterEnter:this.onAfterEnter,onAfterLeave:this.handleAfterLeave,onClickoutside:i?void 0:this.handleClickoutside,renderMask:i?()=>{var r;return d(be,{name:"fade-in-transition",key:"mask",appear:(r=this.internalAppear)!==null&&r!==void 0?r:this.isMounted},{default:()=>this.show?d("div",{"aria-hidden":!0,ref:"containerRef",class:`${e}-modal-mask`,onClick:this.handleClickoutside}):null})}:void 0}),this.$slots)),[[ct,{zIndex:this.zIndex,enabled:this.show}]])}})}});export{At as N};
