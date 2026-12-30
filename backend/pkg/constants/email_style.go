package constants

// emailStyle is the design shared by the email templates.
const emailStyle = `    body { font-family: Arial, sans-serif; background: #f4f6f8; margin: 0; padding: 0; }
    .container { max-width: 600px; margin: 40px auto; background: #ffffff; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 8px rgba(0,0,0,0.08); }
    .header { background: #1d4ed8; padding: 32px; text-align: center; }
    .header h1 { color: #ffffff; margin: 0; font-size: 24px; }
    .header p { color: #bfdbfe; margin: 8px 0 0; font-size: 14px; }
    .body { padding: 32px; }
    .body h2 { color: #1e293b; font-size: 20px; margin-top: 0; }
    .body p { color: #475569; line-height: 1.7; font-size: 15px; }
    .info-box { background: #f1f5f9; border-left: 4px solid #1d4ed8; border-radius: 4px; padding: 16px 20px; margin: 24px 0; }
    .info-box table { width: 100%; border-collapse: collapse; }
    .info-box td { padding: 4px 0; color: #334155; font-size: 14px; }
    .info-box td:first-child { font-weight: bold; width: 130px; color: #1e293b; }
    .footer { background: #f1f5f9; padding: 20px 32px; text-align: center; color: #94a3b8; font-size: 12px; }
`

// The emails in Indonesian put their header text and body between these.
const (
	emailTop = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
  <title>Basekarya</title>
  <style>
` + emailStyle + `  </style>
</head>
<body>
  <div class="container">
    <div class="header">
`
	emailBottom = `
    </div>
    <div class="footer">
      &copy; Basekarya. Email ini dikirim otomatis, mohon tidak membalas.
    </div>
  </div>
</body>
</html>`
)
