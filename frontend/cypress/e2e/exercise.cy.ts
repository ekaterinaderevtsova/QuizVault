describe("Telegram Bot Mini-App", () => {
  it("should authenticate and verify classroom title", () => {
    cy.request("http://localhost/telegram-bot/local-auth")
      .its("status")
      .should("eq", 200);

    cy.visit("http://localhost:5173");

    cy.get("h2.classroom__header-title").should("have.text", "Hi, John!");

    // Create a classroom
    cy.get("button.create-button").click();
    cy.get("input.classroom-modal-input").type("English B2");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.classroom-item").first().click();

    // Create a module
    cy.get("button.create-button").click();
    cy.get("input.module-modal-input").type("sun");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.module-item").first().click();

    // Create words
    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("access");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Verb").click();
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("crucial");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Adjective").click();
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("emphasize");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Verb").click();
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type("The manager emphasized the importance of meeting deadlines.");
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("To give special importance to something in speaking or writing.");
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("setback");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Noun").click();
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type("The project faced a major setback due to a lack of funding.");
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("A difficulty or problem that delays or prevents progress.");
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("take something for granted");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Idiom").click();
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type(
        "Many people take clean water for granted until they experience a shortage.",
      );
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("To not appreciate something because it seems normal or expected.");
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    // Open exercises
    cy.get(".navigation-buttons .exercise-button").last().click();
    cy.get("button.generate-exercise-button").click();
    cy.get(".exercise-input").eq(0).type("access");
    cy.get(".exercise-input").eq(1).type("crucial");
    cy.get(".exercise-input").eq(2).type("emphasize");
    cy.get(".exercise-input").eq(3).type("setback");
    cy.get(".exercise-input").eq(4).type("take something for granted");
    cy.get("button.validate-button").click();
    cy.get("button.back-button").click();

    // Delete the module
    cy.get("div.header-icons").click();
    cy.get("button.modal-delete-btn").click();
    cy.get("button.module-modal-delete-btn").click();

    // Delete the classroom
    cy.contains("svg.header-icon title", "Settings").parent().click();
    cy.get("button.modal-delete-btn").click();
    cy.get("button.classroom-modal-delete-btn").click();
  });
});
