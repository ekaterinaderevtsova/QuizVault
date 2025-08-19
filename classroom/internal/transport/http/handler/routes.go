package handler

import (
	"github.com/gofiber/fiber/v2"
)

func (h *HTTPHandler) SetWordRoutes(router fiber.Router) {
	classroom := router.Group("/classroom")
	{
		classrooms := classroom.Group("/classrooms")
		{
			classrooms.Get("", h.ClassroomHandler.GetAllClassrooms)
			classrooms.Post("", h.ClassroomHandler.CreateClassroom)
			classrooms.Patch("/:classroomId", h.ClassroomHandler.UpdateClassroom)
			classrooms.Delete("/:classroomId", h.ClassroomHandler.DeleteClassroom)
			classrooms.Delete("/:classroomId/exit", h.ClassroomParticipantHandler.LeaveClassroom)

			classroomParticipants := classrooms.Group("/:classroomId/participants")
			{
				classroomParticipants.Get("", h.ClassroomParticipantHandler.GetAllClassroomParticipantsAndInvitees)
				classroomParticipants.Patch("/:participantId", h.ClassroomParticipantHandler.UpdateParticipant)
				classroomParticipants.Delete("/:participantId", h.ClassroomParticipantHandler.DeleteParticipant)
			}

			classroomInvitations := classrooms.Group("/:classroomId/invitations")
			{
				classroomInvitations.Post("", h.ClassroomInvitationHandler.CreateClassroomInvitation)
				classroomInvitations.Delete("/:invitationId", h.ClassroomInvitationHandler.DeleteClassroomInvitation)
			}

			classroomWords := classrooms.Group("/:classroomId/words")
			{
				classroomWords.Patch("/:wordId", h.WordHandler.UpdateWord)
				classroomWords.Delete("/:wordId", h.WordHandler.DeleteWord)

				generating := classroomWords.Group("/generating")
				{
					generating.Post("/definition", h.WordHandler.GenerateDefinition)
					generating.Post("/example", h.WordHandler.GenerateExample)
				}
			}

			modules := classrooms.Group("/:classroomId/modules")
			{
				modules.Post("", h.ModuleHandler.CreateModule)
				modules.Get("", h.ModuleHandler.GetAllModules)
				modules.Patch("/:moduleId", h.ModuleHandler.UpdateModule)
				modules.Delete("/:moduleId", h.ModuleHandler.DeleteModule)

				modules.Get("/:moduleId/words", h.WordHandler.GetAllWordsFromModule)

				moduleWords := modules.Group("/:moduleId/words")
				{
					moduleWords.Post("", h.WordHandler.CreateWord)
				}

				exercises := modules.Group("/:moduleId/exercises")
				{
					exercises.Get("", h.ExerciseHandler.CreateExercise)
				}
			}
		}
		words := classroom.Group("/words")
		{
			words.Get("/search", h.WordHandler.FindWord)
			words.Post("/:wordId", h.WordHandler.CopyWord)
		}
	}
}

// func (h *HTTPHandler) SetWordRoutes(router *gin.Engine) {
// 	classroom := router.Group("/classroom")
// 	{
// 		classrooms := classroom.Group("/classrooms")
// 		{
// 			classrooms.GET("", h.ClassroomHandler.GetAllClassrooms)
// 			classrooms.POST("", h.ClassroomHandler.CreateClassroom)
// 			classrooms.PATCH("/:classroomId", h.ClassroomHandler.UpdateClassroom)
// 			classrooms.DELETE("/:classroomId", h.ClassroomHandler.DeleteClassroom)
// 			classrooms.DELETE("/:classroomId/exit", h.ClassroomParticipantHandler.LeaveClassroom)

// 			classroomParticipants := classrooms.Group("/:classroomId/participants")
// 			{
// 				classroomParticipants.GET("", h.ClassroomParticipantHandler.GetAllClassroomParticipantsAndInvitees)
// 				classroomParticipants.PATCH("/:participantId", h.ClassroomParticipantHandler.UpdateParticipant)
// 				classroomParticipants.DELETE("/:participantId", h.ClassroomParticipantHandler.DeleteParticipant)
// 			}

// 			classroomInvitations := classrooms.Group("/:classroomId/invitations")
// 			{
// 				classroomInvitations.POST("", h.ClassroomInvitationHandler.CreateClassroomInvitation)
// 				classroomInvitations.DELETE("/:invitationId", h.ClassroomInvitationHandler.DeleteClassroomInvitation)
// 			}

// 			classroomWords := classrooms.Group("/:classroomId/words")
// 			{
// 				classroomWords.PATCH("/:wordId", h.WordHandler.UpdateWord)
// 				classroomWords.DELETE("/:wordId", h.WordHandler.DeleteWord)

// 				generating := classroomWords.Group("/generating")
// 				{
// 					generating.POST("/definition", h.WordHandler.GenerateDefinition)
// 					generating.POST("/example", h.WordHandler.GenerateExample)
// 				}
// 			}

// 			modules := classrooms.Group("/:classroomId/modules")
// 			{
// 				modules.POST("", h.ModuleHandler.CreateModule)
// 				modules.GET("", h.ModuleHandler.GetAllModules)
// 				modules.PATCH("/:moduleId", h.ModuleHandler.UpdateModule)
// 				modules.DELETE("/:moduleId", h.ModuleHandler.DeleteModule)

// 				modules.GET("/:moduleId/words", h.WordHandler.GetAllWordsFromModule)

// 				moduleWords := modules.Group("/:moduleId/words")
// 				{
// 					moduleWords.POST("", h.WordHandler.CreateWord)
// 				}

// 				exercises := modules.Group("/:moduleId/exercises")
// 				{
// 					exercises.GET("", h.ExerciseHandler.CreateExercise)
// 				}
// 			}
// 		}

// 		words := classroom.Group("/words")
// 		{
// 			words.GET("/search", h.WordHandler.FindWord)
// 			words.POST("/:wordId", h.WordHandler.CopyWord)
// 		}
// 	}
// }
