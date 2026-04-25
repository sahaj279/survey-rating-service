## Learning from creating this system

- I used singleton pattern here by creating only single possible instance of the service
- I used separation of concerns properly with domain driven design
- I used the repository pattern to separate the data access layer from the business logic layer
- I used the service layer to encapsulate the business logic and provide a clean API for the controllers
- I understood for a particular domain, important things to consider are
     - models (classes service will use)
     - repo (interface)
     - services (API interface and its implementations)