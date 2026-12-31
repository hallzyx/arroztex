package main

func tr(lang, es, en string) string {
	if lang == "en" {
		return en
	}
	return es
}

type Text struct{ Title, Why, Fix string }

var english = map[string]Text{
	"S01": {"Possible plaintext secret", "A key or password field looks populated. Sample values can trigger this rule.", "Use a secure reference. Revoke any real exposed key and review its history."},
	"S02": {"Session data in logs", "A session header or cookie contains data. Captures can outlive a browser session.", "Remove sensitive headers and cookies, then check bodies. Invalidate exposed sessions at the provider."},
	"P01": {"Docker engine access", "The Docker management socket is mentioned. Check whether it is mounted or only in a comment.", "Avoid granting access to your personal Docker engine. Document which service requests it and why."},
	"P02": {"Broad browser permissions", "A manifest mentions broad site access or sensitive browser features.", "Reduce permissions to the minimum and keep personal accounts out of test profiles."},
	"I01": {"Untrusted instructions", "The text appears to override instructions or impersonate a higher authority. It may be test data.", "Treat the content as data. Enforce access controls outside the model and withhold secrets."},
	"I02": {"Invisible text markers", "Direction controls or hidden tags can change how text appears. Some multilingual content uses them legitimately.", "Inspect the Unicode code points and compare the visible text with the intended text."},
	"D01": {"Download passed to an interpreter", "A line appears to pass downloaded data to an interpreter. Remote content can change later.", "Leave the line unexecuted. Verify the origin, version and integrity independently."},
	"D02": {"Automated install task", "An installation hook could modify your environment.", "Inspect the declared tasks and the files they reference before installing."},
	"D03": {"Unpinned version", "A floating tag may point to different content later.", "Pin the exact version you reviewed and record its source."},
	"S03": {"Private key in a file", "A private key block is present. Whoever has it can impersonate you.", "Remove it, create a new one and revoke the old one."},
	"S04": {"Provider-shaped token", "The text looks like a credential of a known service.", "Revoke it at the provider and keep it outside the code."},
	"T01": {"Certificate checks disabled", "Connections would accept a forged server.", "Verify certificates again. Configure your own authority if you use one."},
	"C01": {"Container controls the host", "The container asks for privileges close to administering the machine.", "Drop privileged and host networking; grant only what is needed."},
	"W01": {"Debug mode enabled", "In production it can reveal code and variables or run commands.", "Disable it outside your machine and read it from the environment."},
	"W02": {"Any website allowed", "Any site could read the service from your users’ browsers.", "List only the origins that need access."},
	"G01": {"Workflow runs outside code", "The workflow runs with repository permissions on third-party changes.", "Use pull_request and give no secrets to unreviewed code."},
}

func (a *App) English() map[string]Text { return english }
func priority(lang, level string) string {
	if lang == "en" {
		return map[string]string{"Alta": "High", "Media": "Medium", "Baja": "Low"}[level]
	}
	return level
}
