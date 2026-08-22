const batchID = "example-cycle";
const notice = document.querySelector("#notice");
const request = async (path, options = {}) => {
  const res = await fetch(path, {headers:{"content-type":"application/json"}, ...options});
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(body.error || "请求失败");
  return body;
};
function show(data) {
  const batch = data.batch || {};
  document.querySelector("#batch").innerHTML = `<dt>批次</dt><dd>${batch.id||"—"}</dd><dt>状态</dt><dd>${batch.status||"—"}</dd><dt>分析版本</dt><dd>${batch.analysis_version||0}</dd>`;
  const rows = (data.analysis?.stages || []).map(s => `<tr><td>${s.stage_name}</td><td>${s.status}</td><td>${s.duration_seconds}</td><td>${(s.evidence||[]).map(e=>e.message).join("；")||"—"}</td></tr>`).join("");
  document.querySelector("#stages").innerHTML = rows || `<tr><td colspan="4">尚无分析结果</td></tr>`;
}
async function refresh() { try { show(await request(`/api/batches/${batchID}`)); notice.textContent="已从服务刷新"; } catch (e) { notice.textContent=e.message; } }
document.querySelector("#seed").addEventListener("click", async () => { try { await request("/api/demo", {method:"POST"}); await refresh(); notice.textContent="示例循环已写入并完成分析"; } catch(e) { notice.textContent=e.message; } });
document.querySelector("#refresh").addEventListener("click", refresh);
document.querySelector("#review").addEventListener("submit", async e => { e.preventDefault(); const form=new FormData(e.target); try { await request(`/api/batches/${batchID}/reviews`, {method:"POST", body:JSON.stringify({sensor_id:form.get("sensor"),reason:form.get("reason"),actor:"web-engineer"})}); await refresh(); } catch(err) { notice.textContent=err.message; }});
