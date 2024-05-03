package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func GuardPasswordEmailBodyText(email string) *string {
	s := fmt.Sprintf(`## Login Credentials

Please use credetias below for login.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Security Provider***`, email)

	return aws.String(s)
}

func GuardPasswordEmailBodyHtml(email string, name string, password string) *string {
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
				Subject: Your Credentials for Security Guard App
			  </h2>
			</td>
		  </tr>
		  <tr>
			<td colspan="2" style="padding: 10px">
			  <p>Dear [User],</p>
			  <p>
				We are delighted to inform you that your account for the Security Guard App has been successfully created. Below are your login credentials:
			  </p>
			  <p>
				<ul style="list-style: none; padding: 0 15px;">
				  <li>Email: [Your Email]</li>
				  <li>Password: [Your Password]</li>
				</ul>
			  </p>
			 
			  <p>
				Please keep this information secure and do not share it with anyone.          </p>
			  <p>
				If you encounter any issues or have any questions, feel free to contact our support team at [support@email.com].          </p>
			  <p>
				Thank you for choosing our Security Guard App. We look forward to serving you!</p>
			  <p>
				Best Regards,<br />
				<b>Team Security Guard.</b>
			  </p>
			</td>
		  </tr>
		  <tr>
			<td
			  colspan="2"
			  style="text-align: center; padding: 15px; background-color: #f4f4f4"
			>
			  <p>
				This is a notification email from <b>Team Security Guard</b>. Please do
				not reply to this email.
			  </p>
			</td>
		  </tr>
		</table>
	  </body>
	</html>`
	s = strings.ReplaceAll(s, "[User]", name)
	s = strings.ReplaceAll(s, "[Your Email]", email)
	s = strings.ReplaceAll(s, "[Your Password]", password)
	// s = strings.ReplaceAll(s, "[App_Url]", os.Getenv("S3_BUCKET_URL"))
	str := aws.String(s)
	return str
}
