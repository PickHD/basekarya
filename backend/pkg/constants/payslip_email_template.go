package constants

const PayslipEmailTemplate = emailTop + `      <h1>Slip Gaji</h1>
      <p>Periode {{.Period}}</p>
    </div>
    <div class="body">
      <h2>Halo {{.Name}},</h2>
      <p>Terlampir adalah slip gaji Anda untuk periode <strong>{{.Period}}</strong>.</p>
      <div class="info-box">
        <table>
          <tr><td>Nama</td><td>{{.Name}}</td></tr>
          <tr><td>Periode</td><td>{{.Period}}</td></tr>
          <tr><td>Lampiran</td><td>{{.FileName}}</td></tr>
        </table>
      </div>
      <p>Harap jaga kerahasiaan dokumen ini. Jika ada pertanyaan, silakan hubungi tim HR.</p>
      <p>Salam,<br/><strong>HR Manager</strong></p>` + emailBottom
