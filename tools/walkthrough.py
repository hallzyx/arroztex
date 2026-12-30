"""Walk the app as a first-time user and photograph every step.

The Go backend is simulated, so this checks flow and layout, not the engine.
Usage: python tools/walkthrough.py OUTPUT_FOLDER
"""
import os, pathlib, sys
from playwright.sync_api import sync_playwright

MOCK = """
let spaces=[], sessions=[], remembered=null, turn=0;
const review={Name:"mi-tienda",Demo:false,Files:14,Skipped:0,Truncated:0,Findings:[
 {ID:"S01",Level:"Alta",Area:"Privacidad",Title:"Posible clave en el código",Why:"Una clave publicada puede usarse.",Fix:"Muévela a una variable de entorno.",File:"src/pagos.js",Line:12,Count:1}]};
window.go={main:{App:{
 Language:async()=>"es", English:async()=>({}), DisplayPacks:async()=>({}), History:async()=>[],
 Speech:async()=>({Engine:true,Source:"hex",Size:1}),
 Workspaces:async()=>spaces,
 SaveWorkspace:async(i,n)=>{spaces=[{ID:1,Name:n,Reviews:0}];return 1},
 Sessions:async()=>JSON.parse(JSON.stringify(sessions)),
 SaveSession:async s=>{const v={ID:1,Mode:"assist",Goal:"",Scope:"",Results:[],...s};sessions=[v];return v},
 ImportFolder:async()=>({Key:++turn,Review:review}),
 ReloadSource:async()=>({Key:++turn,Review:review}),
 RememberSource:async()=>remembered={Kind:"folder",Name:"mi-tienda"},
 ProjectSource:async()=>remembered||{},
 PreviewAgent:async(r,g)=>"Eres un analista defensivo...\\n\\nObjetivo: "+g+"\\nArchivos legibles: 14",
 StartAgent:async()=>({ID:5,Status:"review",Used:1,Limit:8,Model:"deepseek",Calls:[{Tool:"search",Input:'{"query":"key"}',Output:"src/pagos.js:12: const key = [oculto]",Sent:false}]}),
 ContinueAgent:async()=>({ID:5,Status:"done",Used:2,Limit:8,Model:"deepseek",Calls:[],Answer:"Observado: una clave escrita en src/pagos.js:12.\\nFalta verificar si sigue activa.",Refs:["src/pagos.js:12"]}),
 StopAgent:async()=>true, CancelTasks:async()=>true,
}}};
"""

def main(out):
    out.mkdir(parents=True, exist_ok=True)
    url = (pathlib.Path(__file__).resolve().parents[1] / "ui/index.html").as_uri()
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM") or None)
        page = browser.new_page(viewport=dict(width=1230, height=800))
        errors, clicks, count = [], [], [0]
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.add_init_script(MOCK)
        page.goto(url)

        def shot(name):
            page.wait_for_timeout(350)
            count[0] += 1
            page.screenshot(path=str(out / f"{count[0]:02d}-{name}.png"))

        def click(selector):
            page.locator(selector).first.click()
            clicks.append(selector)

        page.wait_for_selector("#tour")
        shot("recorrido")
        click("#tourSkip")
        shot("inicio")
        page.locator("#stepNew input").fill("Tienda")
        click("#stepNew button")
        page.wait_for_selector("#stepProject")
        shot("proyecto-creado")
        click("#folder")
        page.wait_for_selector("#nextStep")
        shot("codigo-abierto")
        click("#nextStep")
        page.wait_for_selector("#stepSession")
        shot("crear-sesion")
        page.locator("#stepSession input").fill("Secretos antes de publicar")
        click("#stepSession button")
        page.wait_for_selector("#s1")
        shot("sesion")
        page.locator("#sGoal").fill("Buscar claves expuestas")
        page.locator("#newTask input").fill("Revisar claves en los pagos")
        click("#newTask button")
        page.wait_for_selector("[data-investigate]")
        page.locator("#s2").scroll_into_view_if_needed()
        shot("plan")
        click("[data-investigate]")
        page.wait_for_selector("#startAgent")
        shot("vista-previa")
        page.evaluate("cfg.Key='synthetic'")
        click("#startAgent")
        page.wait_for_selector("#continueAgent")
        page.locator("#continueAgent").scroll_into_view_if_needed()
        shot("aprobar-envio")
        click("#continueAgent")
        page.wait_for_selector(".result")
        page.locator("#s4").scroll_into_view_if_needed()
        shot("resultado")
        page.locator("[data-verdict]").select_option("confirmed")
        page.wait_for_selector(".result.confirmed")
        page.locator("#s4").scroll_into_view_if_needed()
        shot("confirmado")
        page.evaluate("cur=undefined")
        click("[data-nav=start]")
        page.wait_for_selector("#reloadHome")
        shot("volver-otro-dia")
        print("Clicks from first launch to a confirmed result:", len(clicks) - 1)
        print("Page errors:", errors)
        browser.close()
        assert not errors, errors

if __name__ == "__main__":
    main(pathlib.Path(sys.argv[1] if len(sys.argv) > 1 else "walkthrough"))
