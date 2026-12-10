// PM2 process definition for TextAI.
//
// install.sh rewrites every "/opt/textai" below to the real install directory,
// so this file can be edited in place before a manual deployment too.
//
// Useful commands:
//   pm2 startOrReload /opt/textai/ecosystem.config.js   # start or hot reload
//   pm2 logs textai                                      # tail the logs
//   pm2 restart textai                                   # restart
//   pm2 save && pm2 startup                              # persist across reboot
//
module.exports = {
  apps: [
    {
      name: 'textai',
      // Working directory determines where the .env file is looked up.
      cwd: '/opt/textai',
      script: '/opt/textai/textai',
      // Run the Go binary directly instead of wrapping it in a Node process.
      interpreter: 'none',
      instances: 1,
      exec_mode: 'fork',
      autorestart: true,
      max_restarts: 30,
      restart_delay: 3000,
      // Give the server time to drain websocket connections on stop.
      kill_timeout: 15000,
      out_file: '/opt/textai/data/textai.out.log',
      error_file: '/opt/textai/data/textai.err.log',
      merge_logs: true,
      time: true,
      env: {
        // Fallback only: values already present in the environment win over .env.
        TEXTAI_ENV: 'production'
      }
    }
  ]
};
