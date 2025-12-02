# iLoveDailies - A terminal tool to help you with your favourite meeting of the day

## General Idea

A command line tool which is executed in your terminal and prepares a short summary of your work from the day before. MVP version will only look at the commit history of your current branch, but in the future, a list of git repos could be provided, access to jira could help get more info, and overall other tools where work is being done. 

## MVP

1. Get commit hashes for from repo the command is being executed, filtered by the author
2. Get commit messages and code changes and put into file
3. Gather contributions from github/gitlab, like reviews comments etc?
4. Send summary to LLM and ask to review
5. Save LLM summary into file, ready to be used on daily. 

## Notes

### Ideas
- A lot can be accomplished by simply using the right git command, like the message, commit, date, probably also the changes. The changes can be thrown into an llm to summarise them.
- The basci command `ild` should return changes from the previous work day. Corner case here would be executing it on monday, when it should get resutls for friday, rather then sunday.
- Additional flags could be used to summarise the week, or month, or whole sprint.
- Other ideas for flags: get summary for specific date, get changes for specific project only, specify changes for specific user (this would still only work best for local changes, since local branches commits get squashed, although branches still get pushed, so maybe i would have access to those commits made locally, something to test i guess).
- Need a config file to specify the user name or names, configure what projects should be searched, it would be anoying to have to execute the command in a specific git.

### Examples

```shell
$ ild

[COMMITS]
feature/branch-name
    14VNLIF Add button to new component
    385LGKJ Refactor component for button

feature/branch-name-2
    KGF8FDF Add button to new component
    LKJF881 Refactor component for button

[REPO CONTRIB]
Nothing contributes

```

``` Candidates for getting data
git log --all --pretty=format:"%h %s" --author="Phillip Ławniczak" --since=1.day
```
