if trigger_wait("laptop", "onKeyPressed", "Ctrl+Shift+A")
then
  -- first minimize all programs on the laptop and desktop
  action_perform("laptop", "minimizeAllWindows")
  action_perform("desktop", "minimizeAllWindows")
  
  -- before starting vs code, first check that it isn't already running  
  if query_send("laptop", "isRunning", "vs code") then
    action_perform("laptop", "closeProgram", "vs code")
  end
  
  -- open 2 code editors on the laptop
  action_perform("laptop", "start", "code C:/dev/go-service")
  action_perform("laptop", "start", "code C:/dev/server")  
  
  -- open spotify on the desktop only if it isn't already open  
  if not query_send("desktop", "isRunning", "spotify") then
    action_perform("desktop", "start", "spotify")    
  end        
  
  -- in the future, also do this:
  -- action_perform("light", "powerOn")
        
end