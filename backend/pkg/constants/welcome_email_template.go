package constants

const WelcomeEmailTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
  <title>Welcome to {{.CompanyName}}</title>
  <style>
` + emailStyle + `  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>Welcome to {{.CompanyName}}!</h1>
      <p>We are thrilled to have you on board.</p>
    </div>
    <div class="body">
      <h2>Dear {{.FullName}},</h2>
      <p>
        We are delighted to welcome you to the <strong>{{.CompanyName}}</strong> family.
        Your journey with us starts on <strong>{{.StartDate}}</strong>, and we look forward to achieving great things together.
      </p>
      <div class="info-box">
        <table>
          <tr><td>Name</td><td>{{.FullName}}</td></tr>
          <tr><td>Position</td><td>{{.Position}}</td></tr>
          <tr><td>Department</td><td>{{.Department}}</td></tr>
          <tr><td>Start Date</td><td>{{.StartDate}}</td></tr>
        </table>
      </div>
      <p>
        Our HR and IT teams will be in touch to help you get set up and settled in.
        If you have any questions before your first day, feel free to reach out.
      </p>
      <p>Looking forward to working with you!</p>
      <p>Warm regards,<br/><strong>{{.CompanyName}} HR Team</strong></p>
    </div>
    <div class="footer">
      &copy; {{.CompanyName}}. This email was sent automatically by the HR system.
    </div>
  </div>
</body>
</html>`
