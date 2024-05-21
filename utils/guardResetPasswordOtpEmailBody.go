package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func GuardResetPasswordOtpEmailBodyText(otp string) *string {
	s := fmt.Sprintf(`## Otp for reset password

Please use the 6-digit OTP below for reset your password.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Security Provider***`, otp)

	return aws.String(s)
}

func GuardResetPasswordOtpEmailBodyHtml(name string, otp string) *string {
	s := `<!DOCTYPE html>
	<html lang="en">
	  <head>
		<meta charset="UTF-8" />
		<meta name="viewport" content="width=device-width, initial-scale=1.0" />
		<title></title>
		<style>
		  body {
			font-family: Arial, sans-serif;
			line-height: 1.6;
			margin: 0;
			padding: 0;
		  }
	
		  table {
			width: 100%;
			max-width: 600px;
			margin: 0 auto;
		  }
	
		  th,
		  td {
			padding: 10px;
			text-align: left;
			border-bottom: 1px solid #ddd;
		  }
	
		  th {
			background-color: #4caf50;
			color: white;
		  }
		</style>
	  </head>
	
	  <body>
		<table>
		  <tr>
			<td style="border: none">
			  <h2 style="margin-bottom: 0">
				Reset Your Password - Security Guard App
			  </h2>
			</td>
		  </tr>
		  <tr>
			<td colspan="2" style="padding: 10px">
			  <p>Dear [Guard Name],</p>
			  <p>
				We received a request to reset the password for your Security Guard App account. If you did not initiate this request, please disregard this email.
			  </p>
			  <p>Your One-Time Password (OTP) to reset your password is:<br>
				OTP: [OTP Code]
			  </p>
			  <p>Please enter this OTP on the password reset page when prompted.</p>
			  <p>
				This OTP will expire in 10 minutes for security reasons.
			  </p>
			  <p>If you have any issues or questions, please contact our support team at [support email or phone number].</p>
			  <p>
				Thank you for your cooperation.
			  </p>
			  <p>
				Best Regards,<br />
				<b>Security Guard App Team.</b>
			  </p>
			</td>
		  </tr>
		  <tr>
			<td
			  colspan="2"
			  style="text-align: center; padding: 15px; background-color: #f4f4f4"
			>
			  <p>
				This is a notification email from <b>Security Guard App Team</b>. Please do
				not reply to this email.
			  </p>
			</td>
		  </tr>
		</table>
	  </body>
	</html>`
	s = strings.ReplaceAll(s, "[Guard Name]", name)
	s = strings.ReplaceAll(s, "[OTP Code]", otp)
	str := aws.String(s)
	return str
}
