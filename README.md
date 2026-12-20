# Nats Terminal User Interface

- Only use Ai for repetitive helpers
- Use [tview](https://github.com/rivo/tview)
- Interactive CLI

## Commands

- Publish
- Subscribe
- Request
- Reply

## UI Flow

```mermaid
flowchart TD
    A[Initial screen] -- Enter nats url --> B[Show commands]
    B -- Enter publish --> C[Show `subject` and `message`]
    B -- Enter subscribe --> D[Show `subject`]
    B -- Enter request --> E[Show `subject` and `message`]
    B -- Enter reply --> F[Show `subject` and `message`]
```

## Tasks

- [ ] Setup initial terminal UI --doing
- [ ] Get nats url
- [ ] Show commands
- [ ] Share nats url with other command Models
- [ ] Publish
    - [ ] UI
    - [ ] Functionality
- [ ] Subscribe
- [ ] Request
- [ ] Reply
- [ ] Fix text input cursor blinking issue
