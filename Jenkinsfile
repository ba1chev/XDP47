pipeline {
  agent any
  environment {
    GO_VERSION = "1.23"
    WORKDIR    = "source"
    IMAGE_REPO = "ghcr.io/${env.GITHUB_REPO ?: 'example/xdp47'}"
  }
  stages {
    stage('Checkout') {
      steps { checkout scm }
    }
    stage('Lint/Test') {
      steps {
        sh """
          cd ${WORKDIR}
          gofmt -w \$(gofmt -l .)
          go test ./...
        """
      }
    }
    stage('SAST') {
      steps { sh "cd ${WORKDIR} && gosec ./..." }
    }
    stage('Build Images') {
      steps {
        sh """
          docker build -f ${WORKDIR}/docker/control/Dockerfile -t ${IMAGE_REPO}-control:${env.BUILD_NUMBER} ${WORKDIR}
          docker build -f ${WORKDIR}/docker/agent/Dockerfile   -t ${IMAGE_REPO}-agent:${env.BUILD_NUMBER} ${WORKDIR}
          docker build -f ${WORKDIR}/docker/app/Dockerfile     -t ${IMAGE_REPO}-demoapp:${env.BUILD_NUMBER} ${WORKDIR}
        """
      }
    }
    stage('Scan Images') {
      steps {
        sh """
          trivy image --exit-code 1 --severity CRITICAL,HIGH ${IMAGE_REPO}-control:${env.BUILD_NUMBER}
          trivy image --exit-code 1 --severity CRITICAL,HIGH ${IMAGE_REPO}-agent:${env.BUILD_NUMBER}
          trivy image --exit-code 1 --severity CRITICAL,HIGH ${IMAGE_REPO}-demoapp:${env.BUILD_NUMBER}
        """
      }
    }
    stage('Push') {
      when { branch 'main' }
      steps {
        sh """
          docker push ${IMAGE_REPO}-control:${env.BUILD_NUMBER}
          docker push ${IMAGE_REPO}-agent:${env.BUILD_NUMBER}
          docker push ${IMAGE_REPO}-demoapp:${env.BUILD_NUMBER}
        """
      }
    }
    stage('Deploy to K8s (Helm)') {
      when { branch 'main' }
      steps {
        sh """
          helm upgrade --install xdp47 ${WORKDIR}/deploy/helm/xdp47 \
            --set control.image=${IMAGE_REPO}-control:${env.BUILD_NUMBER} \
            --set agent.image=${IMAGE_REPO}-agent:${env.BUILD_NUMBER}
        """
      }
    }
  }
}
