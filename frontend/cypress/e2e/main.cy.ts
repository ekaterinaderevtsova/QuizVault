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
    cy.get("input.module-modal-input").type("Education");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.module-item").first().click();

    // Create words
    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Assignment");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Noun").click();
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();
    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Attend");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Verb").click();
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    // Open cards
    cy.get(".navigation-buttons .exercise-button").first().click();
    cy.get(".card-navigation button").first().should("not.be.disabled").click();
    cy.get(".card-navigation button").last().should("not.be.disabled").click();
    cy.get("button.back-button").click();

    // Open exercises
    cy.get(".navigation-buttons .exercise-button").last().click();
    cy.get("button.validate-button").click();
    cy.get("button.generate-exercise-button").click();
    cy.get("button.back-button").click();

    // Update the word
    cy.get("button.word-item__menu-button").eq(1).click();
    cy.get(".word-item__menu").within(() => {
      cy.contains("button", "Edit").click();
    });
    cy.get(".input-group")
      .first()
      .find("textarea.word-modal-input")
      .type("We have to submit our assignment by Friday.");
    cy.get(".input-group")
      .last()
      .find("textarea.word-modal-input")
      .type("A piece of work given to students.");
    cy.get("button.modal-submit-btn").click();

    // Copy the word
    cy.get("button.back-button").click();
    cy.get("button.back-button").click();
    cy.get("button.create-button").click();
    cy.get("input.classroom-modal-input").type("English C1");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.classroom-item").first().click();
    cy.get("button.create-button").click();
    cy.get("input.module-modal-input").type("Education");
    cy.get("button.modal-submit-btn").click();
    cy.get("div.module-item").first().click();
    cy.get("button.create-button").click();
    cy.get("input.word-modal-input").type("Cram");
    cy.get(".custom-select-wrapper").click();
    cy.get("li.custom-select-option").contains("Verb").click();
    cy.get(".input-group").eq(0).find(".generate-btn").click();
    cy.get(".input-group").eq(1).find(".generate-btn").click();
    cy.wait(1000);
    cy.get("button.modal-submit-btn").click();

    cy.get("button.word-item__menu-button").eq(0).click();
    cy.get(".word-item__menu").within(() => {
      cy.contains("button", "Copy").click();
    });
    cy.get(".word-modal-input").select("English B2");
    cy.get(".word-modal-input").last().select("Education");
    cy.get("button.modal-submit-btn").click();

    // Search the word
    cy.get("button.back-button").click();
    cy.get("button.back-button").click();
    cy.get("div.classroom__search").click();
    cy.get("div.find-word__input").type("Cram");
    //Check that 2 words are found
    //cy.get("div.classroom__header").should("have.text", "Hi, John!");
    cy.get("div.found-word-item").should("have.length", 2);
    cy.get("div.find-word-results")
      .find("div.found-word-item:has(span:contains('English C1'))")
      .click();

    // Delete the word
    cy.get("button.word-item__menu-button").eq(0).click();
    cy.get(".word-item__menu").within(() => {
      cy.contains("button", "Delete").click();
    });
    cy.get("button.word-modal-delete-btn").should("be.visible").click();

    // Update the module
    cy.get("div.header-icons").click();
    cy.get("input.module-modal-input").clear().type("Study");
    cy.get("button.modal-submit-btn").click();

    // Delete the module
    cy.get("div.header-icons").click();
    cy.get("button.modal-delete-btn").click();
    cy.get("button.module-modal-delete-btn").click();

    // Update the classroom
    cy.contains("svg.header-icon title", "Settings").parent().click();
    cy.get(".classroom-modal-input").clear().type("English B2");
    cy.get("button.modal-submit-btn").click();

    // Delete the classrooms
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
