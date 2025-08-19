describe("Telegram Bot Mini-App", () => {
  it("should authenticate and verify classroom title", () => {
    cy.request("http://localhost/telegram-bot/local-auth")
      .its("status")
      .should("eq", 200);

    cy.visit("http://localhost:5173");

    cy.get("h2.classroom__header-title").should("have.text", "Hi, John!");

    // Create the first classroom
    cy.get("button.create-button").click();
    cy.get("input.classroom-modal-input").type("English B1");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.classroom-item").first().click();

    // Create a module
    cy.get("button.create-button").click();
    cy.get("input.module-modal-input").type("traveling");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.module-item").first().click();

    // Create words
    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Destination");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Noun").click();
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type("Paris is a popular holiday destination.");
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("The place where someone is going.");
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Itinerary");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Noun").click();
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type("Our itinerary includes visits to three famous landmarks.");
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("A plan or schedule for a trip.");
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Book");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Verb").click();
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type("We booked a hotel for our trip next weekend.");
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("To arrange for someone to have a seat, room, or ticket.");
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    // Update the last word
    cy.get("button.word-item__menu-button").eq(0).click();
    cy.get(".word-item__menu").within(() => {
      cy.contains("button", "Edit").click();
    });
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .clear()
      .type("We booked a hotel for our trip next weekend.");
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .clear()
      .type("To arrange for someone to have a seat, room, or ticket.");
    cy.get("button.modal-submit-btn").click();

    // Leave module and classroom
    cy.get("button.back-button").click();
    cy.get("button.back-button").click();

    // Create the second classroom
    cy.get("button.create-button").click();
    cy.get("input.classroom-modal-input").type("English B2");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.classroom-item").first().click();

    // Create a module
    cy.get("button.create-button").click();
    cy.get("input.module-modal-input").type("work");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.module-item").first().click();

    // Create words
    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Negotiate");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Verb").click();
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type("He negotiated a higher salary with his boss.");
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("To discuss something in order to reach an agreement.");
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Demanding");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Adjective").click();
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type("Being a doctor is a very demanding job..");
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("Requiring a lot of effort and attention.");
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Layoff");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Noun").click();
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Crowded");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Adjective").click();
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    // Copy word
    cy.get("button.word-item__menu-button").eq(0).click();
    cy.get(".word-item__menu").within(() => {
      cy.contains("button", "Copy").click();
    });
    cy.get(".word-modal-input").select("English B1");
    cy.get(".word-modal-input").last().select("traveling");
    cy.get("button.modal-submit-btn").click();

    // Check the word was copied
    cy.get("button.back-button").click();
    cy.get("button.back-button").click();
    cy.get(".classroom-item")
      .eq(1)
      .find(".classroom-item__title")
      .should("contain.text", "English B1")
      .click();
    cy.get(".module-item")
      .eq(0)
      .find(".module-item__title")
      .should("contain.text", "traveling")
      .click();
    cy.get(".word-item__word").first().should("have.text", "Crowded");

    // Delete the word
    cy.get("button.word-item__menu-button").eq(0).click();
    cy.get(".word-item__menu").within(() => {
      cy.contains("button", "Delete").click();
    });
    cy.get("button.word-modal-delete-btn").should("be.visible").click();

    // Delete all classrooms
    cy.get("button.back-button").click();
    cy.contains("svg.header-icon title", "Settings").parent().click();
    cy.get("button.modal-delete-btn").click();
    cy.get("button.classroom-modal-delete-btn").click();
    cy.get(".classroom-item")
      .eq(0)
      .find(".classroom-item__title")
      .should("contain.text", "English B2")
      .click();
    cy.contains("svg.header-icon title", "Settings").parent().click();
    cy.get("button.modal-delete-btn").click();
    cy.get("button.classroom-modal-delete-btn").click();
  });
});
