# Clawx

Clawx is a claude based package manager. 

Package can be define with a markdown file. The markdown file's SHA is verified by the cli, and then execute claude "<markdown file>"

All the executions are logged.

There are two parts to the project.

clawx cli and clawx server.

clawx server acts as a repo server. A github repo can also be a repo server.

clawx list, lists all the packages from repo. 

clawx add <repo url> add the registry url.

clawx install <app name> does the SHA verification, fetch the markdown and run the sequence.

All the operations are summarized and recorded. Create a pseudo shell when claude is invoked. 
