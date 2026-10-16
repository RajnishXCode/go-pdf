package pdf

import (
	"fmt"
	"strings"

	"go-pdf/models"

	"github.com/go-pdf/fpdf"
)

func GenerateResume(resume models.Resume, outputPath string) error {
	pdf := fpdf.New("P", "mm", "A4", "")

	pdf.SetMargins(15, 12, 15)
	pdf.SetAutoPageBreak(true, 12)

	pdf.AddPage()

	// =========================================================
	// HEADER
	// =========================================================

	pdf.SetFont("Arial", "B", 22)

	pdf.CellFormat(
		110,
		10,
		resume.Name,
		"",
		0,
		"L",
		false,
		0,
		"",
	)

	// Email
	pdf.SetFont("Arial", "", 9)

	pdf.CellFormat(
		70,
		5,
		resume.Email,
		"",
		1,
		"R",
		false,
		0,
		"",
	)

	// Move back to the same horizontal position as the email column
	pdf.SetX(125)

	// Phone
	pdf.CellFormat(
		70,
		5,
		resume.Phone,
		"",
		1,
		"R",
		false,
		0,
		"",
	)

	pdf.Ln(3)

	pdf.Ln(3)

	// =========================================================
	// PROFESSIONAL SUMMARY
	// =========================================================

	// addSectionTitle(pdf, "PROFESSIONAL SUMMARY")

	// pdf.SetFont("Arial", "", 9)

	// pdf.MultiCell(
	// 	0,
	// 	4.5,
	// 	resume.Summary,
	// 	"",
	// 	"L",
	// 	false,
	// )

	// pdf.Ln(3)

	// =========================================================
	// EDUCATION
	// =========================================================

	addSectionTitle(pdf, "EDUCATION")

	for _, education := range resume.Education {
		pdf.SetFont("Arial", "B", 10)

		pdf.CellFormat(
			0,
			5,
			education.Degree,
			"",
			1,
			"L",
			false,
			0,
			"",
		)

		pdf.SetFont("Arial", "", 9)

		pdf.CellFormat(
			0,
			5,
			education.Institution,
			"",
			1,
			"L",
			false,
			0,
			"",
		)

		pdf.SetFont("Arial", "I", 8.5)

		pdf.CellFormat(
			0,
			4.5,
			fmt.Sprintf(
				"%s    |    %s",
				education.GraduationYear,
				education.Marks,
			),
			"",
			1,
			"L",
			false,
			0,
			"",
		)
	}

	pdf.Ln(3)

	// =========================================================
	// SKILLS
	// =========================================================

	addSectionTitle(pdf, "SKILL SUMMARY")

	pdf.SetFont("Arial", "", 9)

	pdf.MultiCell(
		0,
		5,
		strings.Join(resume.Skills, ", "),
		"",
		"L",
		false,
	)

	pdf.Ln(3)

	// =========================================================
	// WORK EXPERIENCE
	// =========================================================

	addSectionTitle(pdf, "WORK EXPERIENCE")

	for _, experience := range resume.Experience {

		// Job title
		pdf.SetFont("Arial", "B", 10)

		pdf.CellFormat(
			145,
			6,
			experience.Position+" - "+experience.Company,
			"",
			0,
			"L",
			false,
			0,
			"",
		)

		// Date
		pdf.SetFont("Arial", "I", 8.5)

		pdf.CellFormat(
			35,
			6,
			fmt.Sprintf(
				"%s - %s",
				experience.StartDate,
				experience.EndDate,
			),
			"",
			1,
			"R",
			false,
			0,
			"",
		)

		// Responsibilities
		pdf.SetFont("Arial", "", 9)

		for _, responsibility := range experience.Responsibilities {
			addBullet(pdf, responsibility)
		}

		pdf.Ln(2)
	}

	// =========================================================
	// PROJECTS
	// =========================================================

	addSectionTitle(pdf, "PROJECTS")

	for _, project := range resume.Projects {

		// Project title
		pdf.SetFont("Arial", "B", 10)

		pdf.CellFormat(
			145,
			6,
			project.Title,
			"",
			0,
			"L",
			false,
			0,
			"",
		)

		// Project type
		pdf.SetFont("Arial", "I", 8.5)

		pdf.CellFormat(
			35,
			6,
			project.Type,
			"",
			1,
			"R",
			false,
			0,
			"",
		)

		pdf.SetFont("Arial", "", 9)

		// Description
		// addBullet(pdf, project.Description)
		pdf.CellFormat(
			180,
			5,
			project.Description,
			"",
			1,
			"L",
			false,
			0,
			"",
		)

		// Role
		// addBullet(pdf, "Role: "+project.Role)
		pdf.CellFormat(
			180,
			5,
			"Role: "+project.Role,
			"",
			1,
			"L",
			false,
			0,
			"",
		)

		// Technologies
		// addBullet(
		// 	pdf,
		// 	"Technologies: "+strings.Join(project.TechStack, ", "),
		// )
		pdf.CellFormat(
			180,
			5,
			"Technologies: "+strings.Join(project.TechStack, ", "),
			"",
			1,
			"L",
			false,
			0,
			"",
		)

		// Link
		// addBullet(pdf, "Link: "+project.Link)
		pdf.CellFormat(
			180,
			5,
			"Link: "+project.Link,
			"",
			1,
			"L",
			false,
			0,
			"",
		)

		pdf.Ln(2)
	}

	return pdf.OutputFileAndClose(outputPath)
}

// =============================================================
// SECTION TITLE
// =============================================================

func addSectionTitle(pdf *fpdf.Fpdf, title string) {
	pdf.SetFont("Arial", "B", 11)

	pdf.CellFormat(
		0,
		7,
		title,
		"",
		1,
		"C",
		false,
		0,
		"",
	)

	y := pdf.GetY()

	pdf.Line(
		15,
		y,
		195,
		y,
	)

	pdf.Ln(2)
}

// =============================================================
// BULLET
// =============================================================

func addBullet(pdf *fpdf.Fpdf, text string) {
	pdf.SetFont("Arial", "", 9)

	// ASCII bullet so we don't need an external Unicode font.
	pdf.CellFormat(
		5,
		4.5,
		"-",
		"",
		0,
		"L",
		false,
		0,
		"",
	)

	pdf.MultiCell(
		175,
		4.5,
		text,
		"",
		"L",
		false,
	)
}
