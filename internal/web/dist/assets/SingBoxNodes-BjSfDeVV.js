import{t as n,y as le,z as Z,a2 as ye,ap as he,aq as ke,d as pe,h as Ce,i as xe,C as be,j as Ne,D as we,p as T,ar as ze,ae as oe,U as Se,M as b,w as t,u as l,r as i,o as d,f as g,L as A,K as k,a,b as y,R as Re,c as re,I as Te,J as Pe}from"./index-CX9tYCgy.js";import{c as $e}from"./certificate-C_0b9yFK.js";import{r as te,B as S}from"./request-DU2aCk7v.js";import{_ as Be}from"./QRCodeModal.vue_vue_type_script_setup_true_lang-CFUbmTI0.js";import{c as Me}from"./clipboard-DXn-fbVu.js";import{u as Ue,N as _}from"./use-message-CuSazcE-.js";import{N as K}from"./Space-BsyKCRXI.js";import{N as ve}from"./Alert-CmItexu5.js";import{a as Le,b as R,N as ce}from"./FormItem-CuF43HmS.js";import{N as ae,a as Ee,b as Ie}from"./Select-xDPnXgfM.js";import{N as Ae}from"./InputNumber-CmSRx8iV.js";import{N as Oe}from"./Popconfirm-CskZsSUY.js";import{N as Ve}from"./Modal-By7dA0Qq.js";import{_ as je}from"./_plugin-vue_export-helper-DlAUqK2U.js";import"./Popover-CVuMH4AK.js";import"./Add-BKnhkR7b.js";import"./use-lock-html-scroll-bQtFYXHs.js";const De=n([le("table",`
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
 `)]),Z("bordered",`
 border: 1px solid var(--n-merged-border-color);
 border-radius: var(--n-border-radius);
 `,[n("tr",[n("&:last-child",[n("td",`
 border-bottom: 0 solid var(--n-merged-border-color);
 `)])])]),Z("single-line",[n("th",`
 border-right: 0px solid var(--n-merged-border-color);
 `),n("td",`
 border-right: 0px solid var(--n-merged-border-color);
 `)]),Z("single-column",[n("tr",[n("&:not(:last-child)",[n("td",`
 border-bottom: 0px solid var(--n-merged-border-color);
 `)])])]),Z("striped",[n("tr:nth-of-type(even)",[n("td","background-color: var(--n-td-color-striped)")])]),ye("bottom-bordered",[n("tr",[n("&:last-child",[n("td",`
 border-bottom: 0px solid var(--n-merged-border-color);
 `)])])])]),he(le("table",`
 background-color: var(--n-td-color-modal);
 --n-merged-border-color: var(--n-border-color-modal);
 `,[n("th",`
 background-color: var(--n-th-color-modal);
 `),n("td",`
 background-color: var(--n-td-color-modal);
 `)])),ke(le("table",`
 background-color: var(--n-td-color-popover);
 --n-merged-border-color: var(--n-border-color-popover);
 `,[n("th",`
 background-color: var(--n-th-color-popover);
 `),n("td",`
 background-color: var(--n-td-color-popover);
 `)]))]),qe=Object.assign(Object.assign({},be.props),{bordered:{type:Boolean,default:!0},bottomBordered:{type:Boolean,default:!0},singleLine:{type:Boolean,default:!0},striped:Boolean,singleColumn:Boolean,size:String}),Fe=pe({name:"Table",props:qe,setup(m){const{mergedClsPrefixRef:c,inlineThemeDisabled:Q,mergedRtlRef:P,mergedComponentPropsRef:h}=xe(m),N=T(()=>{var s,C;return m.size||((C=(s=h==null?void 0:h.value)===null||s===void 0?void 0:s.Table)===null||C===void 0?void 0:C.size)||"medium"}),$=be("Table","-table",De,ze,m,c),z=Ne("Table",P,c),w=T(()=>{const s=N.value,{self:{borderColor:C,tdColor:u,tdColorModal:Y,tdColorPopover:O,thColor:x,thColorModal:V,thColorPopover:B,thTextColor:j,tdTextColor:M,borderRadius:U,thFontWeight:D,lineHeight:L,borderColorModal:q,borderColorPopover:E,tdColorStriped:W,tdColorStripedModal:ee,tdColorStripedPopover:G,[oe("fontSize",s)]:p,[oe("tdPadding",s)]:F,[oe("thPadding",s)]:X},common:{cubicBezierEaseInOut:H}}=$.value;return{"--n-bezier":H,"--n-td-color":u,"--n-td-color-modal":Y,"--n-td-color-popover":O,"--n-td-text-color":M,"--n-border-color":C,"--n-border-color-modal":q,"--n-border-color-popover":E,"--n-border-radius":U,"--n-font-size":p,"--n-th-color":x,"--n-th-color-modal":V,"--n-th-color-popover":B,"--n-th-font-weight":D,"--n-th-text-color":j,"--n-line-height":L,"--n-td-padding":F,"--n-th-padding":X,"--n-td-color-striped":W,"--n-td-color-striped-modal":ee,"--n-td-color-striped-popover":G}}),f=Q?we("table",T(()=>N.value[0]),w,m):void 0;return{rtlEnabled:z,mergedClsPrefix:c,cssVars:Q?void 0:w,themeClass:f==null?void 0:f.themeClass,onRender:f==null?void 0:f.onRender}},render(){var m;const{mergedClsPrefix:c}=this;return(m=this.onRender)===null||m===void 0||m.call(this),Ce("table",{class:[`${c}-table`,this.themeClass,{[`${c}-table--rtl`]:this.rtlEnabled,[`${c}-table--bottom-bordered`]:this.bottomBordered,[`${c}-table--bordered`]:this.bordered,[`${c}-table--single-line`]:this.singleLine,[`${c}-table--single-column`]:this.singleColumn,[`${c}-table--striped`]:this.striped}],style:this.cssVars},this.$slots)}}),ne={list(){return te.get("/sing-box/nodes")},deploy(m){return te.post("/sing-box/nodes",m,{timeout:2e5})},delete(m){return te.delete(`/sing-box/nodes/${m}`)}},He={class:"deploy-fields"},Je={key:0,class:"node-table"},_e=pe({__name:"SingBoxNodes",setup(m){const c=[{label:"VLESS + REALITY · TCP",value:"vless"},{label:"Hysteria2 · UDP",value:"hysteria2"},{label:"TUIC · UDP",value:"tuic"},{label:"AnyTLS · TCP",value:"anytls"}],Q=[{label:"自动生成自签证书",value:"self-signed"},{label:"ACME 自动签发",value:"acme"},{label:"使用已有证书",value:"existing"}],P=Ue(),h=i([]),N=i([]),$=i(!1),z=i(!0),w=i(!1),f=i(),s=i(""),C=i("hysteria2"),u=i("self-signed"),Y=i(""),O=i(""),x=i(null),V=i(""),B=i(""),j=i(""),M=i(""),U=i(null),D=i(!1),L=i(),q=i(!1),E=i(),W=window.location.hostname.replace(/^\[|\]$/g,""),ee=T(()=>N.value.map(r=>({label:`${r.domain} (#${r.id})`,value:r.id}))),G=T(()=>{var r;return((r=N.value.find(e=>e.id===x.value))==null?void 0:r.domain)||""}),p=T(()=>C.value==="vless"),F=T(()=>j.value.trim()||(p.value||u.value==="self-signed"?W:"")),X=T(()=>p.value?!!F.value:u.value==="existing"?x.value!==null:!!(F.value||M.value.trim()));function H(r,e){var o,J;const v=r;return((J=(o=v==null?void 0:v.response)==null?void 0:o.data)==null?void 0:J.message)||(v==null?void 0:v.message)||e}async function me(){const{data:r}=await ne.list();h.value=r.data.nodes,$.value=r.data.running,Y.value=r.data.realityServerName}async function ie(){z.value=!0,s.value="";try{const[r]=await Promise.all([$e.list(),me()]);N.value=(r.data.data||[]).filter(e=>e.certFile&&e.keyFile),!x.value&&N.value.length===1&&(x.value=N.value[0].id)}catch(r){s.value=H(r,"加载失败")}finally{z.value=!1}}async function fe(){if(!(!X.value||w.value)){w.value=!0,s.value="";try{const r=p.value?"reality":u.value,{data:e}=await ne.deploy({protocol:C.value,tlsMode:r,certificateId:r==="existing"?x.value??void 0:void 0,acmeEmail:r==="acme"?V.value.trim():void 0,name:B.value.trim(),host:F.value,serverName:(p.value?O.value:M.value).trim(),port:U.value??0});h.value=[...h.value,e.data],$.value=!0,U.value=null,B.value="",P.success("节点已启动"),e.data.link?se(e.data):(E.value=e.data,q.value=!0)}catch(r){s.value=H(r,"部署失败")}finally{w.value=!1}}}async function ge(r){f.value=r,s.value="";try{await ne.delete(r),h.value=h.value.filter(e=>e.id!==r),h.value.length||($.value=!1),P.success("节点已删除")}catch(e){s.value=H(e,"删除失败")}finally{f.value=void 0}}async function de(r){const e=await Me(r);e.ok?P.success("已复制"):e.method==="manual"?P.warning("请在弹窗中手动复制"):P.error("复制失败")}function se(r){L.value=r,D.value=!0}function ue(r){const e=URL.createObjectURL(new Blob([JSON.stringify(r.clientConfig,null,2)],{type:"application/json"})),v=document.createElement("a");v.href=e,v.download=`rxui-${r.protocol}-${r.port}.json`,document.body.appendChild(v),v.click(),v.remove(),setTimeout(()=>URL.revokeObjectURL(e),1e3)}return Se(async()=>{await ie(),x.value&&(u.value="existing")}),(r,e)=>(d(),b(l(K),{vertical:"",size:16},{default:t(()=>{var v;return[s.value?(d(),b(l(ve),{key:0,type:"error"},{default:t(()=>[g(A(s.value),1)]),_:1})):k("",!0),a(l(ce),{title:"快速部署",segmented:{content:!0}},{default:t(()=>[a(l(Le),null,{default:t(()=>[y("div",He,[a(l(R),{label:"协议",required:""},{default:t(()=>[a(l(ae),{value:C.value,"onUpdate:value":e[0]||(e[0]=o=>C.value=o),options:c},null,8,["value"])]),_:1}),p.value?k("",!0):(d(),b(l(R),{key:0,label:"证书来源"},{default:t(()=>[a(l(ae),{value:u.value,"onUpdate:value":e[1]||(e[1]=o=>u.value=o),options:Q},null,8,["value"])]),_:1})),!p.value&&u.value==="existing"?(d(),b(l(R),{key:1,label:"TLS 证书",required:""},{default:t(()=>[a(l(ae),{value:x.value,"onUpdate:value":e[2]||(e[2]=o=>x.value=o),options:ee.value,placeholder:"请选择已导入的证书"},null,8,["value","options"])]),_:1})):k("",!0),!p.value&&u.value==="acme"?(d(),b(l(R),{key:2,label:"ACME 邮箱"},{default:t(()=>[a(l(_),{value:V.value,"onUpdate:value":e[3]||(e[3]=o=>V.value=o),placeholder:"用于 ACME 账户，选填"},null,8,["value"])]),_:1})):k("",!0),a(l(R),{label:"名称"},{default:t(()=>[a(l(_),{value:B.value,"onUpdate:value":e[4]||(e[4]=o=>B.value=o),maxlength:"128",placeholder:"留空自动命名"},null,8,["value"])]),_:1}),a(l(R),{label:"连接地址"},{default:t(()=>[a(l(_),{value:j.value,"onUpdate:value":e[5]||(e[5]=o=>j.value=o),placeholder:p.value||u.value==="self-signed"?l(W):u.value==="existing"?G.value||"留空使用证书域名":"请输入域名或公网 IP"},null,8,["value","placeholder"])]),_:1}),a(l(R),{label:p.value?"REALITY SNI":"TLS SNI"},{default:t(()=>[p.value?(d(),b(l(_),{key:0,value:O.value,"onUpdate:value":e[6]||(e[6]=o=>O.value=o),placeholder:Y.value},null,8,["value","placeholder"])):(d(),b(l(_),{key:1,value:M.value,"onUpdate:value":e[7]||(e[7]=o=>M.value=o),placeholder:u.value==="existing"?G.value||"留空使用证书域名":"留空使用连接地址"},null,8,["value","placeholder"]))]),_:1},8,["label"]),a(l(R),{label:"端口"},{default:t(()=>[a(l(Ae),{value:U.value,"onUpdate:value":e[8]||(e[8]=o=>U.value=o),min:1,max:65535,precision:0,placeholder:"留空分配空闲端口"},null,8,["value"])]),_:1})]),!p.value&&u.value==="acme"?(d(),b(l(ve),{key:0,type:"info",class:"tls-help"},{default:t(()=>[...e[12]||(e[12]=[g(" 证书地址需要指向本机，并允许公网访问 TCP 80，供 ACME 签发和续期验证。 ",-1)])]),_:1})):k("",!0),a(l(K),{align:"center"},{default:t(()=>[a(l(S),{type:"primary",loading:w.value,disabled:z.value||!X.value||!!f.value,onClick:fe},{default:t(()=>[...e[13]||(e[13]=[g("部署节点",-1)])]),_:1},8,["loading","disabled"]),!p.value&&u.value==="existing"&&!N.value.length&&!z.value?(d(),b(l(Re),{key:0,to:"/certificates"},{default:t(()=>[...e[14]||(e[14]=[g("导入 TLS 证书",-1)])]),_:1})):k("",!0)]),_:1})]),_:1})]),_:1}),a(l(ce),{title:"sing-box 节点",segmented:{content:!0}},{"header-extra":t(()=>[a(l(K),{align:"center"},{default:t(()=>[a(l(Ie),{size:"small",type:$.value?"success":"default"},{default:t(()=>[g(A($.value?"运行中":"已停止"),1)]),_:1},8,["type"]),a(l(S),{size:"small",loading:z.value,disabled:w.value||!!f.value,onClick:ie},{default:t(()=>[...e[15]||(e[15]=[g("刷新",-1)])]),_:1},8,["loading","disabled"])]),_:1})]),default:t(()=>[h.value.length?(d(),re("div",Je,[a(l(Fe),{bordered:!1},{default:t(()=>[e[22]||(e[22]=y("thead",null,[y("tr",null,[y("th",null,"名称"),y("th",null,"协议"),y("th",null,"地址与端口"),y("th",null,"操作")])],-1)),y("tbody",null,[(d(!0),re(Te,null,Pe(h.value,o=>{var J;return d(),re("tr",{key:o.id},[y("td",null,A(o.name),1),y("td",null,A((J=c.find(I=>I.value===o.protocol))==null?void 0:J.label),1),y("td",null,A(o.host)+" · "+A(o.port),1),y("td",null,[a(l(K),null,{default:t(()=>[o.link?(d(),b(l(S),{key:0,size:"small",onClick:I=>de(o.link)},{default:t(()=>[...e[16]||(e[16]=[g("复制链接",-1)])]),_:1},8,["onClick"])):k("",!0),o.link?(d(),b(l(S),{key:1,size:"small",onClick:I=>se(o)},{default:t(()=>[...e[17]||(e[17]=[g("二维码",-1)])]),_:1},8,["onClick"])):k("",!0),a(l(S),{size:"small",onClick:I=>ue(o)},{default:t(()=>[...e[18]||(e[18]=[g("下载客户端配置",-1)])]),_:1},8,["onClick"]),a(l(S),{size:"small",onClick:I=>de(JSON.stringify(o.clientOutbound,null,2))},{default:t(()=>[...e[19]||(e[19]=[g("复制出站 JSON",-1)])]),_:1},8,["onClick"]),a(l(Oe),{"positive-text":"删除节点","negative-text":"取消",onPositiveClick:I=>ge(o.id)},{trigger:t(()=>[a(l(S),{size:"small",type:"error",quaternary:"",loading:f.value===o.id,disabled:w.value||!!f.value},{default:t(()=>[...e[20]||(e[20]=[g("删除",-1)])]),_:1},8,["loading","disabled"])]),default:t(()=>[e[21]||(e[21]=g(" 删除后该节点将无法连接。 ",-1))]),_:2},1032,["onPositiveClick"])]),_:2},1024)])])}),128))])]),_:1})])):z.value?k("",!0):(d(),b(l(Ee),{key:1,description:"还没有部署节点"}))]),_:1}),(v=L.value)!=null&&v.link?(d(),b(Be,{key:1,show:D.value,"onUpdate:show":e[9]||(e[9]=o=>D.value=o),title:L.value.name,link:L.value.link},null,8,["show","title","link"])):k("",!0),E.value?(d(),b(l(Ve),{key:2,show:q.value,"onUpdate:show":e[11]||(e[11]=o=>q.value=o),preset:"card",title:E.value.name,style:{width:"min(440px, 92vw)"}},{default:t(()=>[a(l(K),{vertical:""},{default:t(()=>[e[24]||(e[24]=y("span",null,"客户端配置已包含自签证书。下载后导入 sing-box 客户端即可连接。",-1)),a(l(S),{type:"primary",onClick:e[10]||(e[10]=o=>ue(E.value))},{default:t(()=>[...e[23]||(e[23]=[g("下载客户端配置",-1)])]),_:1})]),_:1})]),_:1},8,["show","title"])):k("",!0)]}),_:1}))}}),ul=je(_e,[["__scopeId","data-v-bf144d79"]]);export{ul as default};
