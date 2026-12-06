import{c as n,a as le,b as Z,d as ye,i as he,e as ke,f as be,h as Ce,u as xe,g as pe,j as Ne,k as we,l as P,t as ze,m as oe,r as te,n as Se,o as Te,p,w as a,q as l,N as Q,s as d,v as Pe,x as s,y as ve,z as f,A,B as k,C as r,D as Re,E as y,F as S,G as ae,H as _,I as $e,J as T,R as Be,K as ce,L as re,M as Me,O as Ue,P as Le,Q as Ee,_ as Ie,S as Ae,T as Oe,U as Ve,V as je}from"./index-Hu6-oteY.js";const De=n([le("table",`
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
 `)]))]),Fe=Object.assign(Object.assign({},pe.props),{bordered:{type:Boolean,default:!0},bottomBordered:{type:Boolean,default:!0},singleLine:{type:Boolean,default:!0},striped:Boolean,singleColumn:Boolean,size:String}),qe=be({name:"Table",props:Fe,setup(g){const{mergedClsPrefixRef:c,inlineThemeDisabled:K,mergedRtlRef:R,mergedComponentPropsRef:h}=xe(g),N=P(()=>{var i,C;return g.size||((C=(i=h==null?void 0:h.value)===null||i===void 0?void 0:i.Table)===null||C===void 0?void 0:C.size)||"medium"}),$=pe("Table","-table",De,ze,g,c),z=Ne("Table",R,c),w=P(()=>{const i=N.value,{self:{borderColor:C,tdColor:u,tdColorModal:Y,tdColorPopover:O,thColor:x,thColorModal:V,thColorPopover:B,thTextColor:j,tdTextColor:M,borderRadius:U,thFontWeight:D,lineHeight:L,borderColorModal:F,borderColorPopover:E,tdColorStriped:G,tdColorStripedModal:ee,tdColorStripedPopover:W,[oe("fontSize",i)]:b,[oe("tdPadding",i)]:q,[oe("thPadding",i)]:X},common:{cubicBezierEaseInOut:H}}=$.value;return{"--n-bezier":H,"--n-td-color":u,"--n-td-color-modal":Y,"--n-td-color-popover":O,"--n-td-text-color":M,"--n-border-color":C,"--n-border-color-modal":F,"--n-border-color-popover":E,"--n-border-radius":U,"--n-font-size":b,"--n-th-color":x,"--n-th-color-modal":V,"--n-th-color-popover":B,"--n-th-font-weight":D,"--n-th-text-color":j,"--n-line-height":L,"--n-td-padding":q,"--n-th-padding":X,"--n-td-color-striped":G,"--n-td-color-striped-modal":ee,"--n-td-color-striped-popover":W}}),m=K?we("table",P(()=>N.value[0]),w,g):void 0;return{rtlEnabled:z,mergedClsPrefix:c,cssVars:K?void 0:w,themeClass:m==null?void 0:m.themeClass,onRender:m==null?void 0:m.onRender}},render(){var g;const{mergedClsPrefix:c}=this;return(g=this.onRender)===null||g===void 0||g.call(this),Ce("table",{class:[`${c}-table`,this.themeClass,{[`${c}-table--rtl`]:this.rtlEnabled,[`${c}-table--bottom-bordered`]:this.bottomBordered,[`${c}-table--bordered`]:this.bordered,[`${c}-table--single-line`]:this.singleLine,[`${c}-table--single-column`]:this.singleColumn,[`${c}-table--striped`]:this.striped}],style:this.cssVars},this.$slots)}}),ne={list(){return te.get("/sing-box/nodes")},deploy(g){return te.post("/sing-box/nodes",g,{timeout:2e5})},delete(g){return te.delete(`/sing-box/nodes/${g}`)}},He={class:"deploy-fields"},Je={key:0,class:"node-table"},Qe=be({__name:"SingBoxNodes",setup(g){const c=[{label:"VLESS + REALITY · TCP",value:"vless"},{label:"Hysteria2 · UDP",value:"hysteria2"},{label:"TUIC · UDP",value:"tuic"},{label:"AnyTLS · TCP",value:"anytls"}],K=[{label:"自动生成自签证书",value:"self-signed"},{label:"ACME 自动签发",value:"acme"},{label:"使用已有证书",value:"existing"}],R=Se(),h=d([]),N=d([]),$=d(!1),z=d(!0),w=d(!1),m=d(),i=d(""),C=d("hysteria2"),u=d("self-signed"),Y=d(""),O=d(""),x=d(null),V=d(""),B=d(""),j=d(""),M=d(""),U=d(null),D=d(!1),L=d(),F=d(!1),E=d(),G=window.location.hostname.replace(/^\[|\]$/g,""),ee=P(()=>N.value.map(t=>({label:`${t.domain} (#${t.id})`,value:t.id}))),W=P(()=>{var t;return((t=N.value.find(e=>e.id===x.value))==null?void 0:t.domain)||""}),b=P(()=>C.value==="vless"),q=P(()=>j.value.trim()||(b.value||u.value==="self-signed"?G:"")),X=P(()=>b.value?!!q.value:u.value==="existing"?x.value!==null:!!(q.value||M.value.trim()));function H(t,e){var o,J;const v=t;return((J=(o=v==null?void 0:v.response)==null?void 0:o.data)==null?void 0:J.message)||(v==null?void 0:v.message)||e}async function ge(){const{data:t}=await ne.list();h.value=t.data.nodes,$.value=t.data.running,Y.value=t.data.realityServerName}async function de(){z.value=!0,i.value="";try{const[t]=await Promise.all([Pe.list(),ge()]);N.value=(t.data.data||[]).filter(e=>e.certFile&&e.keyFile),!x.value&&N.value.length===1&&(x.value=N.value[0].id)}catch(t){i.value=H(t,"加载失败")}finally{z.value=!1}}async function me(){if(!(!X.value||w.value)){w.value=!0,i.value="";try{const t=b.value?"reality":u.value,{data:e}=await ne.deploy({protocol:C.value,tlsMode:t,certificateId:t==="existing"?x.value??void 0:void 0,acmeEmail:t==="acme"?V.value.trim():void 0,name:B.value.trim(),host:q.value,serverName:(b.value?O.value:M.value).trim(),port:U.value??0});h.value=[...h.value,e.data],$.value=!0,U.value=null,B.value="",R.success("节点已启动"),e.data.link?ie(e.data):(E.value=e.data,F.value=!0)}catch(t){i.value=H(t,"部署失败")}finally{w.value=!1}}}async function fe(t){m.value=t,i.value="";try{await ne.delete(t),h.value=h.value.filter(e=>e.id!==t),h.value.length||($.value=!1),R.success("节点已删除")}catch(e){i.value=H(e,"删除失败")}finally{m.value=void 0}}async function se(t){const e=await Ve(t);e.ok?R.success("已复制"):e.method==="manual"?R.warning("请在弹窗中手动复制"):R.error("复制失败")}function ie(t){L.value=t,D.value=!0}function ue(t){const e=URL.createObjectURL(new Blob([JSON.stringify(t.clientConfig,null,2)],{type:"application/json"})),v=document.createElement("a");v.href=e,v.download=`rxui-${t.protocol}-${t.port}.json`,document.body.appendChild(v),v.click(),v.remove(),setTimeout(()=>URL.revokeObjectURL(e),1e3)}return Te(async()=>{await de(),x.value&&(u.value="existing")}),(t,e)=>(s(),p(l(Q),{vertical:"",size:16},{default:a(()=>{var v;return[i.value?(s(),p(l(ve),{key:0,type:"error"},{default:a(()=>[f(A(i.value),1)]),_:1})):k("",!0),r(l(ce),{title:"快速部署",segmented:{content:!0}},{default:a(()=>[r(l(Re),null,{default:a(()=>[y("div",He,[r(l(S),{label:"协议",required:""},{default:a(()=>[r(l(ae),{value:C.value,"onUpdate:value":e[0]||(e[0]=o=>C.value=o),options:c},null,8,["value"])]),_:1}),b.value?k("",!0):(s(),p(l(S),{key:0,label:"证书来源"},{default:a(()=>[r(l(ae),{value:u.value,"onUpdate:value":e[1]||(e[1]=o=>u.value=o),options:K},null,8,["value"])]),_:1})),!b.value&&u.value==="existing"?(s(),p(l(S),{key:1,label:"TLS 证书",required:""},{default:a(()=>[r(l(ae),{value:x.value,"onUpdate:value":e[2]||(e[2]=o=>x.value=o),options:ee.value,placeholder:"请选择已导入的证书"},null,8,["value","options"])]),_:1})):k("",!0),!b.value&&u.value==="acme"?(s(),p(l(S),{key:2,label:"ACME 邮箱"},{default:a(()=>[r(l(_),{value:V.value,"onUpdate:value":e[3]||(e[3]=o=>V.value=o),placeholder:"用于 ACME 账户，选填"},null,8,["value"])]),_:1})):k("",!0),r(l(S),{label:"名称"},{default:a(()=>[r(l(_),{value:B.value,"onUpdate:value":e[4]||(e[4]=o=>B.value=o),maxlength:"128",placeholder:"留空自动命名"},null,8,["value"])]),_:1}),r(l(S),{label:"连接地址"},{default:a(()=>[r(l(_),{value:j.value,"onUpdate:value":e[5]||(e[5]=o=>j.value=o),placeholder:b.value||u.value==="self-signed"?l(G):u.value==="existing"?W.value||"留空使用证书域名":"请输入域名或公网 IP"},null,8,["value","placeholder"])]),_:1}),r(l(S),{label:b.value?"REALITY SNI":"TLS SNI"},{default:a(()=>[b.value?(s(),p(l(_),{key:0,value:O.value,"onUpdate:value":e[6]||(e[6]=o=>O.value=o),placeholder:Y.value},null,8,["value","placeholder"])):(s(),p(l(_),{key:1,value:M.value,"onUpdate:value":e[7]||(e[7]=o=>M.value=o),placeholder:u.value==="existing"?W.value||"留空使用证书域名":"留空使用连接地址"},null,8,["value","placeholder"]))]),_:1},8,["label"]),r(l(S),{label:"端口"},{default:a(()=>[r(l($e),{value:U.value,"onUpdate:value":e[8]||(e[8]=o=>U.value=o),min:1,max:65535,precision:0,placeholder:"留空分配空闲端口"},null,8,["value"])]),_:1})]),!b.value&&u.value==="acme"?(s(),p(l(ve),{key:0,type:"info",class:"tls-help"},{default:a(()=>[...e[12]||(e[12]=[f(" 证书地址需要指向本机，并允许公网访问 TCP 80，供 ACME 签发和续期验证。 ",-1)])]),_:1})):k("",!0),r(l(Q),{align:"center"},{default:a(()=>[r(l(T),{type:"primary",loading:w.value,disabled:z.value||!X.value||!!m.value,onClick:me},{default:a(()=>[...e[13]||(e[13]=[f("部署节点",-1)])]),_:1},8,["loading","disabled"]),!b.value&&u.value==="existing"&&!N.value.length&&!z.value?(s(),p(l(Be),{key:0,to:"/certificates"},{default:a(()=>[...e[14]||(e[14]=[f("导入 TLS 证书",-1)])]),_:1})):k("",!0)]),_:1})]),_:1})]),_:1}),r(l(ce),{title:"sing-box 节点",segmented:{content:!0}},{"header-extra":a(()=>[r(l(Q),{align:"center"},{default:a(()=>[r(l(Ee),{size:"small",type:$.value?"success":"default"},{default:a(()=>[f(A($.value?"运行中":"已停止"),1)]),_:1},8,["type"]),r(l(T),{size:"small",loading:z.value,disabled:w.value||!!m.value,onClick:de},{default:a(()=>[...e[15]||(e[15]=[f("刷新",-1)])]),_:1},8,["loading","disabled"])]),_:1})]),default:a(()=>[h.value.length?(s(),re("div",Je,[r(l(qe),{bordered:!1},{default:a(()=>[e[22]||(e[22]=y("thead",null,[y("tr",null,[y("th",null,"名称"),y("th",null,"协议"),y("th",null,"地址与端口"),y("th",null,"操作")])],-1)),y("tbody",null,[(s(!0),re(Me,null,Ue(h.value,o=>{var J;return s(),re("tr",{key:o.id},[y("td",null,A(o.name),1),y("td",null,A((J=c.find(I=>I.value===o.protocol))==null?void 0:J.label),1),y("td",null,A(o.host)+" · "+A(o.port),1),y("td",null,[r(l(Q),null,{default:a(()=>[o.link?(s(),p(l(T),{key:0,size:"small",onClick:I=>se(o.link)},{default:a(()=>[...e[16]||(e[16]=[f("复制链接",-1)])]),_:1},8,["onClick"])):k("",!0),o.link?(s(),p(l(T),{key:1,size:"small",onClick:I=>ie(o)},{default:a(()=>[...e[17]||(e[17]=[f("二维码",-1)])]),_:1},8,["onClick"])):k("",!0),r(l(T),{size:"small",onClick:I=>ue(o)},{default:a(()=>[...e[18]||(e[18]=[f("下载客户端配置",-1)])]),_:1},8,["onClick"]),r(l(T),{size:"small",onClick:I=>se(JSON.stringify(o.clientOutbound,null,2))},{default:a(()=>[...e[19]||(e[19]=[f("复制出站 JSON",-1)])]),_:1},8,["onClick"]),r(l(Oe),{"positive-text":"删除节点","negative-text":"取消",onPositiveClick:I=>fe(o.id)},{trigger:a(()=>[r(l(T),{size:"small",type:"error",quaternary:"",loading:m.value===o.id,disabled:w.value||!!m.value},{default:a(()=>[...e[20]||(e[20]=[f("删除",-1)])]),_:1},8,["loading","disabled"])]),default:a(()=>[e[21]||(e[21]=f(" 删除后该节点将无法连接。 ",-1))]),_:2},1032,["onPositiveClick"])]),_:2},1024)])])}),128))])]),_:1})])):z.value?k("",!0):(s(),p(l(Le),{key:1,description:"还没有部署节点"}))]),_:1}),(v=L.value)!=null&&v.link?(s(),p(Ie,{key:1,show:D.value,"onUpdate:show":e[9]||(e[9]=o=>D.value=o),title:L.value.name,link:L.value.link},null,8,["show","title","link"])):k("",!0),E.value?(s(),p(l(Ae),{key:2,show:F.value,"onUpdate:show":e[11]||(e[11]=o=>F.value=o),preset:"card",title:E.value.name,style:{width:"min(440px, 92vw)"}},{default:a(()=>[r(l(Q),{vertical:""},{default:a(()=>[e[24]||(e[24]=y("span",null,"客户端配置已包含自签证书。下载后导入 sing-box 客户端即可连接。",-1)),r(l(T),{type:"primary",onClick:e[10]||(e[10]=o=>ue(E.value))},{default:a(()=>[...e[23]||(e[23]=[f("下载客户端配置",-1)])]),_:1})]),_:1})]),_:1},8,["show","title"])):k("",!0)]}),_:1}))}}),Ke=je(Qe,[["__scopeId","data-v-728b14f7"]]);export{Ke as default};
