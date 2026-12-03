package orchestrator

import "net/http"

// DemoPage 提供一个最小可运行的前端演示页：真实消费 /aigc/chat/stream 的 SSE，
// 遇到 slot_fill 事件弹出表单弹窗，填写后回传 slots 触发 eino resume；
// 遇到 confirm 事件弹出确认框。
func DemoPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(demoHTML))
	}
}

const demoHTML = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1"/>
<title>天机学堂 Agent 演示</title>
<style>
 body{font-family:system-ui,Segoe UI,Arial;margin:24px;background:#f7f8fa;color:#222}
 h2{margin:0 0 12px}
 #log{background:#fff;border:1px solid #e3e6eb;border-radius:8px;padding:12px;height:360px;overflow:auto}
 #log div{margin:6px 0;line-height:1.5;white-space:pre-wrap}
 .you{color:#0a7}
 .bot{color:#246}
 .think{color:#888;font-size:13px}
 .row{display:flex;gap:8px;margin:12px 0}
 #q{flex:1;padding:10px;border:1px solid #ccd;border-radius:8px}
 button{padding:10px 16px;border:0;border-radius:8px;background:#2563eb;color:#fff;cursor:pointer}
 #modal{display:none;position:fixed;inset:0;background:rgba(0,0,0,.35);align-items:center;justify-content:center}
 #modal .card{background:#fff;padding:20px;border-radius:12px;min-width:320px;max-width:520px}
 #modal label{display:block;margin:8px 0 4px;font-size:14px}
 #modal input{width:100%;padding:8px;border:1px solid #ccd;border-radius:6px}
</style>
</head>
<body>
<h2>天机学堂 Agent 演示（模拟数据 / 无需 Key）</h2>
<div id="log"></div>
<div class="row">
  <input id="q" placeholder="试试：帮我查一下Go课程 / 查一下我的学习进度 / 帮我买课程1"/>
  <button onclick="ask()">发送</button>
</div>
<div id="modal"><div class="card" id="modalCard"></div></div>
<script>
var convId = '';
var logEl = document.getElementById('log');
function add(cls, who, text){
  var d = document.createElement('div');
  d.className = cls;
  d.textContent = who + ': ' + text;
  logEl.appendChild(d); logEl.scrollTop = logEl.scrollHeight;
}
async function send(body){
  var res = await fetch('/aigc/chat/stream', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(body)});
  if(!res.body){ add('think','','流式不支持'); return; }
  var reader = res.body.getReader(); var dec = new TextDecoder(); var buf = '';
  while(true){
    var r = await reader.read();
    if(r.done) break;
    buf += dec.decode(r.value, {stream:true});
    var idx;
    while((idx = buf.indexOf('\n\n')) >= 0){
      handleChunk(buf.slice(0, idx));
      buf = buf.slice(idx + 2);
    }
  }
}
function handleChunk(chunk){
  var lines = chunk.split('\n');
  var dataLine = null;
  for(var i=0;i<lines.length;i++){ if(lines[i].indexOf('data: ') === 0){ dataLine = lines[i].slice(6); } }
  if(!dataLine || dataLine === '[DONE]') return;
  var ev; try { ev = JSON.parse(dataLine); } catch(e){ return; }
  var d = ev.data;
  if(ev.type === 'session'){ convId = d.conversationId; }
  else if(ev.type === 'thinking'){ add('think','思考', d.content || ''); }
  else if(ev.type === 'content'){ add('bot','助手', d); }
  else if(ev.type === 'slot_fill'){ showSlotForm(d); }
  else if(ev.type === 'confirm'){ showConfirm(d); }
}
function showSlotForm(fill){
  var fields = (fill.fills && fill.fills.length) ? [] : (fill.fields || []);
  if(fill.fills && fill.fills.length){
    for(var i=0;i<fill.fills.length;i++){ fields = fields.concat(fill.fills[i].fields || []); }
  }
  var html = '<h3>请补充信息</h3><p>' + (fill.message || '') + '</p>';
  for(var j=0;j<fields.length;j++){
    var f = fields[j];
    html += '<label>' + (f.label || f.name) + ' <span style="color:#999">(' + f.name + ')</span></label>';
    if(f.options && f.options.length){
      html += '<input name="' + f.name + '" placeholder="' + (f.example || '') + '" list="opt_' + f.name + '"/>';
      html += '<datalist id="opt_' + f.name + '">';
      for(var k=0;k<f.options.length;k++){ html += '<option value="' + f.options[k] + '">'; }
      html += '</datalist>';
    } else {
      html += '<input name="' + f.name + '" placeholder="' + (f.example || '') + '"/>';
    }
  }
  html += '<div style="margin-top:14px"><button onclick="submitSlots()">提交</button></div>';
  openModal(html);
}
function submitSlots(){
  var card = document.getElementById('modalCard');
  var inputs = card.querySelectorAll('input');
  var slots = {};
  for(var i=0;i<inputs.length;i++){
    var el = inputs[i];
    if(el.value === '') continue;
    var v = el.value;
    if(/^-?\d+$/.test(v)) v = parseInt(v, 10);
    slots[el.name] = v;
  }
  closeModal();
  send({question:'已补充', conversationId:convId, slots:slots});
}
function showConfirm(c){
  var html = '<h3>敏感操作确认</h3><p>' + ((c && c.message) || '') + '</p>' +
    '<div style="margin-top:14px"><button onclick="doConfirm()">确认</button></div>';
  openModal(html);
}
function doConfirm(){ closeModal(); send({question:'确认', conversationId:convId, confirm:true}); }
function openModal(html){ document.getElementById('modalCard').innerHTML = html; document.getElementById('modal').style.display = 'flex'; }
function closeModal(){ document.getElementById('modal').style.display = 'none'; }
function ask(){
  var q = document.getElementById('q').value.trim();
  if(!q) return;
  add('you','你', q);
  document.getElementById('q').value = '';
  send({question:q, conversationId:convId});
}
</script>
</body>
</html>`
