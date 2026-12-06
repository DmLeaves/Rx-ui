import{c as n,a as le,b as W,d as ge,i as me,e as fe,f as ce,h as he,u as ye,g as be,j as ke,k as xe,l as T,t as Ce,m as oe,r as te,n as we,o as Ne,p as h,w as r,q as l,N as q,s as d,v as ze,x as c,y as ue,z as g,A as I,B as k,C as a,D as Pe,E as m,F as z,G as re,H as X,I as Se,J as P,R as Re,K as ve,L as ae,M as Te,O as $e,P as Be,Q as Me,_ as Ue,S as Ee,T as Le,U as Ie,V as Oe}from"./index-Dl7QS17Q.js";const Ae=n([le("table",`
 font-size: var(--n-font-size);
 font-variant-numeric: tabular-nums;
 line-height: var(--n-line-height);
 width: 100%;
 border-radius: var(--n-border-radius) var(--n-border-radius) 0 0;
 text-align: left;
 border-collapse: separate;
 border-spacing: 0;
 overflow: hidden;
 background-color: var(--n-td-color);
 border-color: var(--n-merged-border-color);
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 --n-merged-border-color: var(--n-border-color);
 `,[n("th",`
 white-space: nowrap;
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 text-align: inherit;
 padding: var(--n-th-padding);
 vertical-align: inherit;
 text-transform: none;
 border: 0px solid var(--n-merged-border-color);
 font-weight: var(--n-th-font-weight);
 color: var(--n-th-text-color);
 background-color: var(--n-th-color);
 border-bottom: 1px solid var(--n-merged-border-color);
 border-right: 1px solid var(--n-merged-border-color);
 `,[n("&:last-child",`
 border-right: 0px solid var(--n-merged-border-color);
 `)]),n("td",`
 transition:
 background-color .3s var(--n-bezier),
 border-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 padding: var(--n-td-padding);
 color: var(--n-td-text-color);
 background-color: var(--n-td-color);
 border: 0px solid var(--n-merged-border-color);
 border-right: 1px solid var(--n-merged-border-color);
 border-bottom: 1px solid var(--n-merged-border-color);
 `,[n("&:last-child",`
 border-right: 0px solid var(--n-merged-border-color);
 `)]),W("bordered",`
 border: 1px solid var(--n-merged-border-color);
 border-radius: var(--n-border-radius);
 `,[n("tr",[n("&:last-child",[n("td",`
 border-bottom: 0 solid var(--n-merged-border-color);
 `)])])]),W("single-line",[n("th",`
 border-right: 0px solid var(--n-merged-border-color);
 `),n("td",`
 border-right: 0px solid var(--n-merged-border-color);
 `)]),W("single-column",[n("tr",[n("&:not(:last-child)",[n("td",`
 border-bottom: 0px solid var(--n-merged-border-color);
 `)])])]),W("striped",[n("tr:nth-of-type(even)",[n("td","background-color: var(--n-td-color-striped)")])]),ge("bottom-bordered",[n("tr",[n("&:last-child",[n("td",`
 border-bottom: 0px solid var(--n-merged-border-color);
 `)])])])]),me(le("table",`
 background-color: var(--n-td-color-modal);
 --n-merged-border-color: var(--n-border-color-modal);
 `,[n("th",`
 background-color: var(--n-th-color-modal);
 `),n("td",`
 background-color: var(--n-td-color-modal);
 `)])),fe(le("table",`
 background-color: var(--n-td-color-popover);
 --n-merged-border-color: var(--n-border-color-popover);
 `,[n("th",`
 background-color: var(--n-th-color-popover);
 `),n("td",`
 background-color: var(--n-td-color-popover);
 `)]))]),Ve=Object.assign(Object.assign({},be.props),{bordered:{type:Boolean,default:!0},bottomBordered:{type:Boolean,default:!0},singleLine:{type:Boolean,default:!0},striped:Boolean,singleColumn:Boolean,size:String}),je=ce({name:"Table",props:Ve,setup(b){const{mergedClsPrefixRef:v,inlineThemeDisabled:H,mergedRtlRef:S,mergedComponentPropsRef:f}=ye(b),x=T(()=>{var i,w;return b.size||((w=(i=f==null?void 0:f.value)===null||i===void 0?void 0:i.Table)===null||w===void 0?void 0:w.size)||"medium"}),R=be("Table","-table",Ae,Ce,b,v),N=ke("Table",S,v),C=T(()=>{const i=x.value,{self:{borderColor:w,tdColor:s,tdColorModal:y,tdColorPopover:O,thColor:$,thColorModal:A,thColorPopover:B,thTextColor:M,tdTextColor:V,borderRadius:U,thFontWeight:j,lineHeight:E,borderColorModal:_,borderColorPopover:Y,tdColorStriped:J,tdColorStripedModal:Q,tdColorStripedPopover:K,[oe("fontSize",i)]:D,[oe("tdPadding",i)]:Z,[oe("thPadding",i)]:G},common:{cubicBezierEaseInOut:ee}}=R.value;return{"--n-bezier":ee,"--n-td-color":s,"--n-td-color-modal":y,"--n-td-color-popover":O,"--n-td-text-color":V,"--n-border-color":w,"--n-border-color-modal":_,"--n-border-color-popover":Y,"--n-border-radius":U,"--n-font-size":D,"--n-th-color":$,"--n-th-color-modal":A,"--n-th-color-popover":B,"--n-th-font-weight":j,"--n-th-text-color":M,"--n-line-height":E,"--n-td-padding":Z,"--n-th-padding":G,"--n-td-color-striped":J,"--n-td-color-striped-modal":Q,"--n-td-color-striped-popover":K}}),p=H?xe("table",T(()=>x.value[0]),C,b):void 0;return{rtlEnabled:N,mergedClsPrefix:v,cssVars:H?void 0:C,themeClass:p==null?void 0:p.themeClass,onRender:p==null?void 0:p.onRender}},render(){var b;const{mergedClsPrefix:v}=this;return(b=this.onRender)===null||b===void 0||b.call(this),he("table",{class:[`${v}-table`,this.themeClass,{[`${v}-table--rtl`]:this.rtlEnabled,[`${v}-table--bottom-bordered`]:this.bottomBordered,[`${v}-table--bordered`]:this.bordered,[`${v}-table--single-line`]:this.singleLine,[`${v}-table--single-column`]:this.singleColumn,[`${v}-table--striped`]:this.striped}],style:this.cssVars},this.$slots)}}),ne={list(){return te.get("/sing-box/nodes")},deploy(b){return te.post("/sing-box/nodes",b,{timeout:2e5})},delete(b){return te.delete(`/sing-box/nodes/${b}`)}},De={class:"deploy-fields"},Fe={key:0,class:"node-table"},qe=ce({__name:"SingBoxNodes",setup(b){const v=[{label:"Hysteria2 · UDP",value:"hysteria2"},{label:"TUIC · UDP",value:"tuic"},{label:"AnyTLS · TCP",value:"anytls"}],H=[{label:"自动生成自签证书",value:"self-signed"},{label:"ACME 自动签发",value:"acme"},{label:"使用已有证书",value:"existing"}],S=we(),f=d([]),x=d([]),R=d(!1),N=d(!0),C=d(!1),p=d(),i=d(""),w=d("hysteria2"),s=d("self-signed"),y=d(null),O=d(""),$=d(""),A=d(""),B=d(""),M=d(null),V=d(!1),U=d(),j=d(!1),E=d(),_=window.location.hostname.replace(/^\[|\]$/g,""),Y=T(()=>x.value.map(t=>({label:`${t.domain} (#${t.id})`,value:t.id}))),J=T(()=>{var t;return((t=x.value.find(e=>e.id===y.value))==null?void 0:t.domain)||""}),Q=T(()=>A.value.trim()||(s.value==="self-signed"?_:"")),K=T(()=>s.value==="existing"?y.value!==null:!!(Q.value||B.value.trim()));function D(t,e){var o,F;const u=t;return((F=(o=u==null?void 0:u.response)==null?void 0:o.data)==null?void 0:F.message)||(u==null?void 0:u.message)||e}async function Z(){const{data:t}=await ne.list();f.value=t.data.nodes,R.value=t.data.running}async function G(){N.value=!0,i.value="";try{const[t]=await Promise.all([ze.list(),Z()]);x.value=(t.data.data||[]).filter(e=>e.certFile&&e.keyFile),!y.value&&x.value.length===1&&(y.value=x.value[0].id)}catch(t){i.value=D(t,"加载失败")}finally{N.value=!1}}async function ee(){if(!(!K.value||C.value)){C.value=!0,i.value="";try{const{data:t}=await ne.deploy({protocol:w.value,tlsMode:s.value,certificateId:s.value==="existing"?y.value??void 0:void 0,acmeEmail:s.value==="acme"?O.value.trim():void 0,name:$.value.trim(),host:Q.value,serverName:B.value.trim(),port:M.value??0});f.value=[...f.value,t.data],R.value=!0,M.value=null,$.value="",S.success("节点已启动"),t.data.link?se(t.data):(E.value=t.data,j.value=!0)}catch(t){i.value=D(t,"部署失败")}finally{C.value=!1}}}async function pe(t){p.value=t,i.value="";try{await ne.delete(t),f.value=f.value.filter(e=>e.id!==t),f.value.length||(R.value=!1),S.success("节点已删除")}catch(e){i.value=D(e,"删除失败")}finally{p.value=void 0}}async function de(t){const e=await Ie(t);e.ok?S.success("已复制"):e.method==="manual"?S.warning("请在弹窗中手动复制"):S.error("复制失败")}function se(t){U.value=t,V.value=!0}function ie(t){const e=URL.createObjectURL(new Blob([JSON.stringify(t.clientConfig,null,2)],{type:"application/json"})),u=document.createElement("a");u.href=e,u.download=`rxui-${t.protocol}-${t.port}.json`,document.body.appendChild(u),u.click(),u.remove(),setTimeout(()=>URL.revokeObjectURL(e),1e3)}return Ne(async()=>{await G(),y.value&&(s.value="existing")}),(t,e)=>(c(),h(l(q),{vertical:"",size:16},{default:r(()=>{var u;return[i.value?(c(),h(l(ue),{key:0,type:"error"},{default:r(()=>[g(I(i.value),1)]),_:1})):k("",!0),a(l(ve),{title:"快速部署",segmented:{content:!0}},{default:r(()=>[a(l(Pe),null,{default:r(()=>[m("div",De,[a(l(z),{label:"协议",required:""},{default:r(()=>[a(l(re),{value:w.value,"onUpdate:value":e[0]||(e[0]=o=>w.value=o),options:v},null,8,["value"])]),_:1}),a(l(z),{label:"证书来源"},{default:r(()=>[a(l(re),{value:s.value,"onUpdate:value":e[1]||(e[1]=o=>s.value=o),options:H},null,8,["value"])]),_:1}),s.value==="existing"?(c(),h(l(z),{key:0,label:"TLS 证书",required:""},{default:r(()=>[a(l(re),{value:y.value,"onUpdate:value":e[2]||(e[2]=o=>y.value=o),options:Y.value,placeholder:"请选择已导入的证书"},null,8,["value","options"])]),_:1})):k("",!0),s.value==="acme"?(c(),h(l(z),{key:1,label:"ACME 邮箱"},{default:r(()=>[a(l(X),{value:O.value,"onUpdate:value":e[3]||(e[3]=o=>O.value=o),placeholder:"用于 ACME 账户，选填"},null,8,["value"])]),_:1})):k("",!0),a(l(z),{label:"名称"},{default:r(()=>[a(l(X),{value:$.value,"onUpdate:value":e[4]||(e[4]=o=>$.value=o),maxlength:"128",placeholder:"留空自动命名"},null,8,["value"])]),_:1}),a(l(z),{label:"连接地址"},{default:r(()=>[a(l(X),{value:A.value,"onUpdate:value":e[5]||(e[5]=o=>A.value=o),placeholder:s.value==="existing"?J.value||"留空使用证书域名":s.value==="self-signed"?l(_):"请输入域名或公网 IP"},null,8,["value","placeholder"])]),_:1}),a(l(z),{label:"TLS SNI"},{default:r(()=>[a(l(X),{value:B.value,"onUpdate:value":e[6]||(e[6]=o=>B.value=o),placeholder:s.value==="existing"?J.value||"留空使用证书域名":"留空使用连接地址"},null,8,["value","placeholder"])]),_:1}),a(l(z),{label:"端口"},{default:r(()=>[a(l(Se),{value:M.value,"onUpdate:value":e[7]||(e[7]=o=>M.value=o),min:1,max:65535,precision:0,placeholder:"留空分配空闲端口"},null,8,["value"])]),_:1})]),s.value==="acme"?(c(),h(l(ue),{key:0,type:"info",class:"tls-help"},{default:r(()=>[...e[11]||(e[11]=[g(" 证书地址需要指向本机，并允许公网访问 TCP 80，供 ACME 签发和续期验证。 ",-1)])]),_:1})):k("",!0),a(l(q),{align:"center"},{default:r(()=>[a(l(P),{type:"primary",loading:C.value,disabled:N.value||!K.value||!!p.value,onClick:ee},{default:r(()=>[...e[12]||(e[12]=[g("部署节点",-1)])]),_:1},8,["loading","disabled"]),s.value==="existing"&&!x.value.length&&!N.value?(c(),h(l(Re),{key:0,to:"/certificates"},{default:r(()=>[...e[13]||(e[13]=[g("导入 TLS 证书",-1)])]),_:1})):k("",!0)]),_:1})]),_:1})]),_:1}),a(l(ve),{title:"sing-box 节点",segmented:{content:!0}},{"header-extra":r(()=>[a(l(q),{align:"center"},{default:r(()=>[a(l(Me),{size:"small",type:R.value?"success":"default"},{default:r(()=>[g(I(R.value?"运行中":"已停止"),1)]),_:1},8,["type"]),a(l(P),{size:"small",loading:N.value,disabled:C.value||!!p.value,onClick:G},{default:r(()=>[...e[14]||(e[14]=[g("刷新",-1)])]),_:1},8,["loading","disabled"])]),_:1})]),default:r(()=>[f.value.length?(c(),ae("div",Fe,[a(l(je),{bordered:!1},{default:r(()=>[e[21]||(e[21]=m("thead",null,[m("tr",null,[m("th",null,"名称"),m("th",null,"协议"),m("th",null,"地址与端口"),m("th",null,"操作")])],-1)),m("tbody",null,[(c(!0),ae(Te,null,$e(f.value,o=>{var F;return c(),ae("tr",{key:o.id},[m("td",null,I(o.name),1),m("td",null,I((F=v.find(L=>L.value===o.protocol))==null?void 0:F.label),1),m("td",null,I(o.host)+" · "+I(o.port),1),m("td",null,[a(l(q),null,{default:r(()=>[o.link?(c(),h(l(P),{key:0,size:"small",onClick:L=>de(o.link)},{default:r(()=>[...e[15]||(e[15]=[g("复制链接",-1)])]),_:1},8,["onClick"])):k("",!0),o.link?(c(),h(l(P),{key:1,size:"small",onClick:L=>se(o)},{default:r(()=>[...e[16]||(e[16]=[g("二维码",-1)])]),_:1},8,["onClick"])):k("",!0),a(l(P),{size:"small",onClick:L=>ie(o)},{default:r(()=>[...e[17]||(e[17]=[g("下载客户端配置",-1)])]),_:1},8,["onClick"]),a(l(P),{size:"small",onClick:L=>de(JSON.stringify(o.clientOutbound,null,2))},{default:r(()=>[...e[18]||(e[18]=[g("复制出站 JSON",-1)])]),_:1},8,["onClick"]),a(l(Le),{"positive-text":"删除节点","negative-text":"取消",onPositiveClick:L=>pe(o.id)},{trigger:r(()=>[a(l(P),{size:"small",type:"error",quaternary:"",loading:p.value===o.id,disabled:C.value||!!p.value},{default:r(()=>[...e[19]||(e[19]=[g("删除",-1)])]),_:1},8,["loading","disabled"])]),default:r(()=>[e[20]||(e[20]=g(" 删除后该节点将无法连接。 ",-1))]),_:2},1032,["onPositiveClick"])]),_:2},1024)])])}),128))])]),_:1})])):N.value?k("",!0):(c(),h(l(Be),{key:1,description:"还没有部署节点"}))]),_:1}),(u=U.value)!=null&&u.link?(c(),h(Ue,{key:1,show:V.value,"onUpdate:show":e[8]||(e[8]=o=>V.value=o),title:U.value.name,link:U.value.link},null,8,["show","title","link"])):k("",!0),E.value?(c(),h(l(Ee),{key:2,show:j.value,"onUpdate:show":e[10]||(e[10]=o=>j.value=o),preset:"card",title:E.value.name,style:{width:"min(440px, 92vw)"}},{default:r(()=>[a(l(q),{vertical:""},{default:r(()=>[e[23]||(e[23]=m("span",null,"客户端配置已包含自签证书。下载后导入 sing-box 客户端即可连接。",-1)),a(l(P),{type:"primary",onClick:e[9]||(e[9]=o=>ie(E.value))},{default:r(()=>[...e[22]||(e[22]=[g("下载客户端配置",-1)])]),_:1})]),_:1})]),_:1},8,["show","title"])):k("",!0)]}),_:1}))}}),_e=Oe(qe,[["__scopeId","data-v-2294b81c"]]);export{_e as default};
