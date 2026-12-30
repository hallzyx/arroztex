"""Exercise the bundled UI with a synthetic Wails bridge and no network."""
import pathlib
from playwright.sync_api import sync_playwright

url = (pathlib.Path(__file__).resolve().parents[1] / "ui/index.html").as_uri()
mock = """
window.go={main:{App:{
 ReadPlan: async()=>({Generation:1,Steps:["Priorizar","Corregir","Verificar"].map(Title=>({Title,Goal:"Review",Items:["Example"]})),Status:["ready","ready","ready"],Used:0,Limit:3}),
 LoadKey:async()=>({}), CanRememberKey:async()=>true, VoiceRequested:async()=>false,
 Edits:async()=>[{ID:1,Path:"a-long/path/to/some/configuration-file.example.yaml",Start:3,End:4,Old:"  volumes: - /var/run/docker.sock:/var/run/docker.sock",New:"",Reason:"Remove host access",Status:"proposed",Caution:"run"}],
 Language:async()=>"es", English:async()=>({}),
 DisplayPacks:async()=>({}), Workspaces:async()=>[{ID:1,Name:"Atlas",Reviews:0}],
 History:async()=>[],
 Speech:async()=>({Engine:false,Source:"",Size:527797280,ModelName:"Cohere Transcribe 2 Nano",ModelLicense:"Apache 2.0",DownloadOwner:"handy-computer · Hugging Face"}),
 RememberSource:async()=>({}), ProjectSource:async()=>({Kind:"folder",Name:"a-rather-long-project-folder-name-for-wrapping"}),
 Sessions:async()=>[{ID:1,Workspace:1,Title:"Synthetic session",Goal:"Review",Scope:"Sample",Results:[{Task:"Check the synthetic configuration",Answer:"Observed a value in a-long/path/to/some/configuration-file.example.yaml:12. Needs checking.",Status:"pending",When:"2026-01-01 10:00",Refs:["a-long/path/to/some/configuration-file.example.yaml:12"]}],Tasks:[{Title:"Check the synthetic configuration for exposed values",Status:"todo",Source:"agent"},{Title:"Verify",Status:"done",Source:"user"}]}],
 Activity:async()=>[{ID:1,Kind:"demo",Status:"done",Review:1,Count:1,Skipped:0,Millis:40,Started:"2026-01-01T10:00:00Z"}],
 Demo:async()=>({Key:1, Review:{Demo:true,Name:"Atlas",Files:1,Findings:[
 {ID:"S01",Area:"Privacidad",Title:"Synthetic",Level:"Alta",Why:"Example",Fix:"Example",Line:1,File:"sample.txt"}
 ]}})
}}}
"""
with sync_playwright() as pw:
    browser = pw.chromium.launch(channel="chrome", headless=True)
    failures = []
    for width, height, scale in [(1230,810,1),(840,610,1),(672,488,1.25),(560,407,1.5)]:
        page = browser.new_page(viewport=dict(width=width,height=height),device_scale_factor=scale)
        page.set_default_timeout(6000)
        page.on("pageerror",lambda e:failures.append(str(e)))
        page.route("https://**/*",lambda route:route.abort())
        page.route("http://**/*",lambda route:route.abort())
        page.add_init_script(mock)
        page.goto(url)
        page.wait_for_selector("#tour")
        box = page.locator("#tour").bounding_box()
        assert box["x"] >= 0 and box["y"] >= 0, ("tour off screen", width, box)
        page.locator("#tourSkip").click()
        page.locator("#demo").click()
        page.wait_for_selector("[data-area]")
        page.locator('[data-nav="home"]').focus()
        page.keyboard.press("ArrowDown")
        assert page.locator("[data-nav=list]").evaluate("e=>e===document.activeElement")
        page.keyboard.press("F6")
        assert page.locator("#page").evaluate("e=>e===document.activeElement")
        page.locator("[data-area]").first.focus()
        page.keyboard.press("Space")
        page.wait_for_selector("[data-nav=list][aria-current=page]")
        for lang in ("en","es"):
            page.locator("#lang").select_option(lang)
            assert page.locator("html").get_attribute("lang")==lang
            page.locator("[data-nav=start]").click()
            page.locator("#github").click()
            assert page.locator("#repoURL").is_visible()
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth+1")
            for name in ("home","work","activity","reports","list","fix","inventory","packs","redact","har","settings","help"):
                page.locator(f"[data-nav={name}]").click()
                page.wait_for_selector("#page h1")
                overflow = page.evaluate("""() => {
                  const root = document.documentElement
                  const aside = document.querySelector('aside')
                  return Math.max(root.scrollWidth-root.clientWidth,aside.scrollWidth-aside.clientWidth)
                }""")
                if overflow>1:
                    failures.append((width,lang,name,overflow))
            page.locator("[data-nav=home]").click()
            page.locator("#guide").click()
            page.locator("#checkedStage").check()
            page.wait_for_selector('[data-lane="3"] [data-step="0"]')
            if page.evaluate("document.documentElement.scrollWidth-document.documentElement.clientWidth")>1:
                failures.append((width,lang,"workflow"))
            page.locator("[data-nav=work]").click()
            page.locator("#sessions [data-session]").click()
            page.wait_for_selector(".board")
            overflow = page.evaluate("document.documentElement.scrollWidth-document.documentElement.clientWidth")
            if overflow>1:
                failures.append((width,lang,"session",overflow))
        print("Checked 28 screens and two launch views",width,height,scale,flush=True)
        page.close()
    browser.close()
    assert not failures, failures
